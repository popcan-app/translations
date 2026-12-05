package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/popcan-app/translations/internal/androidgen"
	"github.com/popcan-app/translations/internal/catalog"
	"github.com/popcan-app/translations/internal/tsgen"
)

const usage = `usage: strings [-root dir] <command>

commands:
  check   validate every locale against the source and fail when gen/ is stale
  gen     write gen/ts and gen/android
  fmt     rewrite locale files in canonical form
  keys    print every message key of the source locale
`

var errFailed = errors.New("failed")

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		if !errors.Is(err, errFailed) {
			fmt.Fprintln(os.Stderr, "strings:", err)
		}
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	fl := flag.NewFlagSet("strings", flag.ContinueOnError)
	fl.SetOutput(stderr)
	fl.Usage = func() { fmt.Fprint(stderr, usage) }
	root := fl.String("root", ".", "repository root")
	if err := fl.Parse(args); err != nil {
		return err
	}
	if fl.NArg() != 1 {
		fl.Usage()
		return errFailed
	}
	r := repo{root: *root, stdout: stdout, stderr: stderr}
	switch fl.Arg(0) {
	case "check":
		return r.check()
	case "gen":
		return r.gen()
	case "fmt":
		return r.fmt()
	case "keys":
		return r.keys()
	default:
		fl.Usage()
		return errFailed
	}
}

type repo struct {
	root           string
	stdout, stderr io.Writer
}

func (r repo) locales() string { return filepath.Join(r.root, "locales") }

func (r repo) load() (*catalog.Catalog, error) {
	c, problems := catalog.Load(os.DirFS(r.locales()))
	for _, p := range problems {
		fmt.Fprintln(r.stderr, "locales/"+p.String())
	}
	if len(problems) > 0 {
		fmt.Fprintf(r.stderr, "%d problems\n", len(problems))
		return nil, errFailed
	}
	return c, nil
}

func (r repo) render(c *catalog.Catalog) (map[string][]byte, error) {
	files := map[string][]byte{}
	for name, data := range tsgen.Render(c) {
		files["ts/"+name] = data
	}
	android, problems := androidgen.Render(c)
	for _, p := range problems {
		fmt.Fprintf(r.stderr, "android: %s: %v\n", p.Key, p.Err)
	}
	if len(problems) > 0 {
		return nil, errFailed
	}
	for name, data := range android {
		files["android/"+name] = data
	}
	return files, nil
}

func (r repo) existing() (map[string]bool, error) {
	out := map[string]bool{}
	gen := filepath.Join(r.root, "gen")
	for _, sub := range []string{"ts", "android"} {
		err := filepath.WalkDir(filepath.Join(gen, sub), func(p string, d fs.DirEntry, err error) error {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			if err != nil {
				return err
			}
			if !d.IsDir() {
				rel, err := filepath.Rel(gen, p)
				if err != nil {
					return err
				}
				out[filepath.ToSlash(rel)] = true
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

func sorted[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func (r repo) check() error {
	c, err := r.load()
	if err != nil {
		return err
	}
	files, err := r.render(c)
	if err != nil {
		return err
	}
	have, err := r.existing()
	if err != nil {
		return err
	}
	stale := 0
	for _, name := range sorted(files) {
		got, err := os.ReadFile(filepath.Join(r.root, "gen", name))
		if err != nil || !bytes.Equal(got, files[name]) {
			fmt.Fprintf(r.stderr, "gen/%s is stale\n", name)
			stale++
		}
	}
	for _, name := range sorted(have) {
		if _, ok := files[name]; !ok {
			fmt.Fprintf(r.stderr, "gen/%s is not generated\n", name)
			stale++
		}
	}
	if stale > 0 {
		fmt.Fprintln(r.stderr, "run make gen")
		return errFailed
	}
	fmt.Fprintf(r.stdout, "%d locales, %d namespaces, %d messages ok\n",
		len(c.Locales), len(c.Locales[c.Meta.Source]), countMessages(c))
	return nil
}

func countMessages(c *catalog.Catalog) int {
	n := 0
	for _, ns := range c.Namespaces(c.Meta.Source) {
		n += len(ns.Messages)
	}
	return n
}

func (r repo) gen() error {
	c, err := r.load()
	if err != nil {
		return err
	}
	files, err := r.render(c)
	if err != nil {
		return err
	}
	have, err := r.existing()
	if err != nil {
		return err
	}
	for _, name := range sorted(have) {
		if _, ok := files[name]; !ok {
			if err := os.Remove(filepath.Join(r.root, "gen", name)); err != nil {
				return err
			}
		}
	}
	for _, name := range sorted(files) {
		p := filepath.Join(r.root, "gen", name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, files[name], 0o644); err != nil {
			return err
		}
	}
	return nil
}

func (r repo) fmt() error {
	failed := false
	err := filepath.WalkDir(r.locales(), func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(p, ".json") || filepath.Base(p) == catalog.MetaFile {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		f, err := catalog.Decode(data)
		if err != nil {
			fmt.Fprintf(r.stderr, "%s: %v\n", p, err)
			failed = true
			return nil
		}
		if out := catalog.Encode(f.Entries); !bytes.Equal(out, data) {
			return os.WriteFile(p, out, 0o644)
		}
		return nil
	})
	if err != nil {
		return err
	}
	if failed {
		return errFailed
	}
	return nil
}

func (r repo) keys() error {
	c, err := r.load()
	if err != nil {
		return err
	}
	for _, ns := range c.Namespaces(c.Meta.Source) {
		for _, m := range ns.Messages {
			fmt.Fprintln(r.stdout, ns.Name+"."+m.Key)
		}
	}
	return nil
}
