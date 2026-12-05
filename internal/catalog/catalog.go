package catalog

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"path"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/popcan-app/translations/internal/icu"
)

const (
	MetaFile     = "meta.json"
	notesSuffix  = ".notes.json"
	maxFiles     = 1000
	maxNoteBytes = 1000
)

type Problem struct {
	Path string
	Key  string
	Msg  string
}

func (p Problem) String() string {
	if p.Key == "" {
		return p.Path + ": " + p.Msg
	}
	return p.Path + ": " + p.Key + ": " + p.Msg
}

type Message struct {
	Key  string
	Text string
	AST  *icu.Message
	Sig  icu.Signature
}

type Namespace struct {
	Name     string
	Messages []Message
	Notes    map[string]string
}

func (n *Namespace) Lookup(key string) (Message, bool) {
	i, ok := slices.BinarySearchFunc(n.Messages, key, func(m Message, k string) int { return strings.Compare(m.Key, k) })
	if !ok {
		return Message{}, false
	}
	return n.Messages[i], true
}

type Catalog struct {
	Meta    *Meta
	Locales map[string]map[string]*Namespace
}

func (c *Catalog) Namespaces(locale string) []*Namespace {
	m := c.Locales[locale]
	names := make([]string, 0, len(m))
	for n := range m {
		names = append(names, n)
	}
	slices.Sort(names)
	out := make([]*Namespace, 0, len(names))
	for _, n := range names {
		out = append(out, m[n])
	}
	return out
}

func (c *Catalog) TargetNamespaces(want []string) []string {
	var out []string
	for _, ns := range c.Namespaces(c.Meta.Source) {
		if slices.Contains(want, "*") || slices.Contains(want, ns.Name) {
			out = append(out, ns.Name)
		}
	}
	return out
}

type loader struct {
	fsys     fs.FS
	problems []Problem
}

func (l *loader) add(p, key, format string, args ...any) {
	l.problems = append(l.problems, Problem{Path: p, Key: key, Msg: fmt.Sprintf(format, args...)})
}

func readFile(fsys fs.FS, name string) ([]byte, error) {
	f, err := fsys.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, MaxFileSize+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxFileSize {
		return nil, ErrTooLarge
	}
	return data, nil
}

func Load(fsys fs.FS) (*Catalog, []Problem) {
	l := &loader{fsys: fsys}
	data, err := readFile(fsys, MetaFile)
	if err != nil {
		l.add(MetaFile, "", "%v", err)
		return nil, l.problems
	}
	meta, err := DecodeMeta(data)
	if err != nil {
		l.add(MetaFile, "", "%v", err)
		return nil, l.problems
	}
	for _, p := range meta.problems() {
		l.add(MetaFile, "", "%s", p)
	}
	if len(l.problems) > 0 {
		return nil, l.problems
	}
	c := &Catalog{Meta: meta, Locales: map[string]map[string]*Namespace{}}
	l.dirs(meta)
	for _, code := range meta.LocaleCodes() {
		c.Locales[code] = l.locale(meta, code)
	}
	l.compare(c)
	l.targets(c)
	sortProblems(l.problems)
	return c, l.problems
}

func sortProblems(ps []Problem) {
	slices.SortStableFunc(ps, func(a, b Problem) int {
		if c := strings.Compare(a.Path, b.Path); c != 0 {
			return c
		}
		if c := strings.Compare(a.Key, b.Key); c != 0 {
			return c
		}
		return strings.Compare(a.Msg, b.Msg)
	})
}

func (l *loader) dirs(meta *Meta) {
	entries, err := fs.ReadDir(l.fsys, ".")
	if err != nil {
		l.add(".", "", "%v", err)
		return
	}
	for _, e := range entries {
		name := e.Name()
		switch {
		case name == MetaFile && e.Type().IsRegular():
		case e.IsDir() && meta.Locales[name].Status != "":
		default:
			l.add(name, "", "not a locale directory of meta.json")
		}
	}
	for _, code := range meta.LocaleCodes() {
		if st, err := fs.Stat(l.fsys, code); err != nil || !st.IsDir() {
			l.add(code, "", "locale directory missing")
		}
	}
}

func (l *loader) locale(meta *Meta, code string) map[string]*Namespace {
	out := map[string]*Namespace{}
	entries, err := fs.ReadDir(l.fsys, code)
	if err != nil {
		return out
	}
	if len(entries) > maxFiles {
		l.add(code, "", "too many files")
		return out
	}
	notes := map[string]string{}
	for _, e := range entries {
		name := e.Name()
		p := path.Join(code, name)
		if !e.Type().IsRegular() {
			l.add(p, "", "not a regular file")
			continue
		}
		switch {
		case strings.HasSuffix(name, notesSuffix):
			ns := strings.TrimSuffix(name, notesSuffix)
			if code != meta.Source {
				l.add(p, "", "notes belong to the source locale only")
				continue
			}
			if !namespaceRe.MatchString(ns) {
				l.add(p, "", "bad namespace name")
				continue
			}
			notes[ns] = p
		case strings.HasSuffix(name, ".json"):
			ns := strings.TrimSuffix(name, ".json")
			if !namespaceRe.MatchString(ns) {
				l.add(p, "", "bad namespace name")
				continue
			}
			if n := l.namespace(meta.Locales[code], p, ns); n != nil {
				out[ns] = n
			}
		default:
			l.add(p, "", "unexpected file")
		}
	}
	for _, ns := range sortedKeys(notes) {
		p := notes[ns]
		n, ok := out[ns]
		if !ok {
			l.add(p, "", "notes for a namespace that does not exist")
			continue
		}
		n.Notes = l.notes(p, n)
	}
	return out
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func (l *loader) decode(p string) *File {
	data, err := readFile(l.fsys, p)
	if err != nil {
		l.add(p, "", "%v", err)
		return nil
	}
	if !utf8.Valid(data) {
		l.add(p, "", "not UTF-8")
		return nil
	}
	f, err := Decode(data)
	if err != nil {
		l.add(p, "", "%v", err)
		return nil
	}
	if !bytes.Equal(data, Encode(f.Entries)) {
		l.add(p, "", "not in canonical form (sorted keys, two-space indent, trailing newline); run make fmt")
	}
	return f
}

func (l *loader) namespace(loc Locale, p, name string) *Namespace {
	f := l.decode(p)
	if f == nil {
		return nil
	}
	n := &Namespace{Name: name}
	for _, e := range f.Entries {
		if !ValidKey(e.Key) {
			l.add(p, e.Key, "bad key: dotted segments of [a-z][a-zA-Z0-9]*")
			continue
		}
		if msg := lintText(e.Key, e.Value); msg != "" {
			l.add(p, e.Key, "%s", msg)
			continue
		}
		ast, err := icu.Parse(e.Value)
		if err != nil {
			l.add(p, e.Key, "%v", err)
			continue
		}
		sig, err := ast.Signature()
		if err != nil {
			l.add(p, e.Key, "%v", err)
			continue
		}
		l.plurals(loc, p, e.Key, ast)
		n.Messages = append(n.Messages, Message{Key: e.Key, Text: e.Value, AST: ast, Sig: sig})
	}
	slices.SortFunc(n.Messages, func(a, b Message) int { return strings.Compare(a.Key, b.Key) })
	for i := 1; i < len(n.Messages); i++ {
		prev, cur := n.Messages[i-1].Key, n.Messages[i].Key
		if strings.HasPrefix(cur, prev+".") {
			l.add(p, cur, "key %q is also a group", prev)
		}
	}
	return n
}

func (l *loader) plurals(loc Locale, p, key string, ast *icu.Message) {
	icu.Walk(ast.Nodes, func(n *icu.Node) {
		var cats []string
		switch n.Type {
		case icu.TypePlural:
			cats = loc.Plural
		case icu.TypeSelectOrdinal:
			cats = loc.Ordinal
		default:
			return
		}
		var have []string
		for _, c := range n.Cases {
			if strings.HasPrefix(c.Key, "=") {
				continue
			}
			if !slices.Contains(cats, c.Key) {
				l.add(p, key, "%s category %q is not used by this locale (%s)", n.Type, c.Key, strings.Join(cats, ", "))
			}
			have = append(have, c.Key)
		}
		for _, c := range cats {
			if !slices.Contains(have, c) {
				l.add(p, key, "%s of {%s} lacks the %q category", n.Type, n.Name, c)
			}
		}
	})
}

func (l *loader) notes(p string, n *Namespace) map[string]string {
	f := l.decode(p)
	if f == nil {
		return nil
	}
	out := map[string]string{}
	for _, e := range f.Entries {
		if _, ok := n.Lookup(e.Key); !ok {
			l.add(p, e.Key, "note for a key that does not exist")
			continue
		}
		if strings.TrimSpace(e.Value) == "" || len(e.Value) > maxNoteBytes {
			l.add(p, e.Key, "note must be non-empty and at most %d bytes", maxNoteBytes)
			continue
		}
		out[e.Key] = e.Value
	}
	return out
}

func lintText(key, s string) string {
	switch {
	case s == "":
		return "empty message"
	case strings.TrimSpace(s) != s && !isSeparator(key):
		return "leading or trailing whitespace"
	case strings.Contains(s, "  "):
		return "double space"
	}
	for _, r := range s {
		switch {
		case r == '\n':
		case r == utf8.RuneError:
			return "invalid UTF-8"
		case unicode.IsControl(r):
			return "control character"
		case unicode.Is(unicode.Bidi_Control, r):
			return "bidi control character"
		case r == 0x2028 || r == 0x2029 || r == 0xFEFF:
			return "line or paragraph separator or BOM"
		}
	}
	return ""
}

func isSeparator(key string) bool {
	last := key[strings.LastIndexByte(key, '.')+1:]
	return last == "separator" || strings.HasSuffix(last, "Separator")
}

func (l *loader) compare(c *Catalog) {
	src := c.Locales[c.Meta.Source]
	for _, code := range c.Meta.LocaleCodes() {
		if code == c.Meta.Source {
			continue
		}
		loc := c.Meta.Locales[code]
		for _, name := range sortedKeys(src) {
			if _, ok := c.Locales[code][name]; !ok && loc.Status == StatusComplete {
				l.add(path.Join(code, name+".json"), "", "missing: the locale is complete")
			}
		}
		for _, name := range sortedKeys(c.Locales[code]) {
			n := c.Locales[code][name]
			p := path.Join(code, name+".json")
			sn, ok := src[name]
			if !ok {
				l.add(p, "", "namespace does not exist in %s", c.Meta.Source)
				continue
			}
			for _, m := range n.Messages {
				sm, ok := sn.Lookup(m.Key)
				if !ok {
					l.add(p, m.Key, "unused: not in %s", c.Meta.Source)
					continue
				}
				if !m.Sig.Equal(sm.Sig) {
					l.add(p, m.Key, "arguments or tags differ from %s", c.Meta.Source)
				}
				if (m.AST.TopPlural() == nil) != (sm.AST.TopPlural() == nil) {
					l.add(p, m.Key, "must be a whole-message plural exactly when %s is", c.Meta.Source)
				}
			}
			if loc.Status == StatusComplete {
				for _, sm := range sn.Messages {
					if _, ok := n.Lookup(sm.Key); !ok {
						l.add(p, sm.Key, "missing: the locale is complete")
					}
				}
			}
		}
	}
}

func (l *loader) targets(c *Catalog) {
	src := c.Locales[c.Meta.Source]
	for kind, names := range map[string][]string{"ts": c.Meta.Targets.TS, "android": c.Meta.Targets.Android} {
		for _, n := range names {
			if _, ok := src[n]; !ok && n != "*" {
				l.add(MetaFile, "", "targets.%s names namespace %q that does not exist", kind, n)
			}
		}
	}
}
