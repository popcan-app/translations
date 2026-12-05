package androidgen

import (
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/popcan-app/translations/internal/catalog"
)

var update = flag.Bool("update", false, "rewrite golden files")

const meta = `{
  "source": "en",
  "locales": {
    "en": {"name": "English", "native": "English", "dir": "ltr", "plural": ["one", "other"], "ordinal": ["other"], "status": "complete"},
    "pt-BR": {"name": "Portuguese (Brazil)", "native": "Português (Brasil)", "dir": "ltr", "plural": ["one", "many", "other"], "ordinal": ["other"], "status": "partial"}
  },
  "targets": {"ts": [], "android": ["device"]}
}`

func load(t *testing.T, en, pt string) (*catalog.Catalog, []catalog.Problem) {
	t.Helper()
	fsys := fstest.MapFS{
		"meta.json":         {Data: []byte(meta)},
		"en/device.json":    {Data: []byte(en)},
		"pt-BR/device.json": {Data: []byte(pt)},
		"en/web.json":       {Data: []byte("{\n  \"x\": \"{k, select, a {A} other {B}}\"\n}\n")},
	}
	return catalog.Load(fsys)
}

const en = `{
  "apps.count": "{count, plural, one {# app} other {# apps}}",
  "escape": "It's \"50%\" & '<more>' \\ done\nnext",
  "greeting": "{name} has {count, number} items",
  "marked": "Tap <b>Clear all</b>",
  "question": "?Why",
  "recents.clearAll": "Clear all"
}
`

const pt = `{
  "apps.count": "{count, plural, one {# app} many {# de apps} other {# apps}}",
  "greeting": "{count, number} itens de {name}"
}
`

func TestRenderGolden(t *testing.T) {
	c, problems := load(t, en, pt)
	if len(problems) > 0 {
		t.Fatalf("fixture: %v", problems)
	}
	files, ps := Render(c)
	if len(ps) > 0 {
		t.Fatalf("render: %v", ps)
	}
	if len(files) != 2 {
		t.Fatalf("files = %v", files)
	}
	for name, got := range files {
		golden := filepath.Join("testdata", strings.ReplaceAll(name, "/", "_")+".golden")
		if *update {
			if err := os.WriteFile(golden, got, 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(golden)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != string(want) {
			t.Errorf("%s differs from %s; run go test ./... -update\n%s", name, golden, got)
		}
	}
}

func TestUnsupported(t *testing.T) {
	tests := []string{
		`{k, select, a {A} other {B}}`,
		`{d, date, short}`,
		`{n, number, percent}`,
		`Open <link>it</link>`,
		`{n, plural, =0 {none} one {#} other {#}}`,
		`{n, selectordinal, other {#th}}`,
		`{n} and {m, plural, one {# x} other {# xs}}`,
	}
	for _, msg := range tests {
		data := "{\n  \"x\": " + quoteJSON(msg) + "\n}\n"
		c, problems := load(t, data, "{}\n")
		if len(problems) > 0 {
			t.Fatalf("%s: %v", msg, problems)
		}
		_, ps := Render(c)
		if len(ps) == 0 || !errors.Is(ps[0].Err, ErrUnsupported) {
			t.Errorf("%s: problems = %v, want unsupported", msg, ps)
		}
	}
}

func quoteJSON(s string) string {
	return string(catalog.Encode([]catalog.Entry{{Key: "k", Value: s}})[len("{\n  \"k\": ") : len(catalog.Encode([]catalog.Entry{{Key: "k", Value: s}}))-3])
}

func TestCollision(t *testing.T) {
	c, problems := load(t, "{\n  \"a.bC\": \"x\",\n  \"a.b_c\": \"y\"\n}\n", "{}\n")
	if len(problems) == 0 {
		_, ps := Render(c)
		if len(ps) == 0 {
			t.Fatal("collision not reported")
		}
	}
	c, problems = load(t, "{\n  \"a.b\": \"y\",\n  \"aB\": \"x\"\n}\n", "{}\n")
	if len(problems) > 0 {
		t.Fatal(problems)
	}
	if _, ps := Render(c); len(ps) == 0 || !strings.Contains(ps[0].Err.Error(), "collides") {
		t.Fatalf("collision not reported: %v", ps)
	}
}

func TestNames(t *testing.T) {
	tests := []struct{ in, want string }{
		{"pt-BR", "values-pt-rBR"},
		{"de", "values-de"},
		{"zh-Hant-TW", "values-b+zh+Hant+TW"},
		{"es-419", "values-b+es+419"},
	}
	for _, tt := range tests {
		if got := ResourceDir(tt.in); got != tt.want {
			t.Errorf("ResourceDir(%s) = %s, want %s", tt.in, got, tt.want)
		}
	}
	if got := ResourceName("device", "recents.clearAll"); got != "device_recents_clear_all" {
		t.Errorf("ResourceName = %s", got)
	}
}
