package tsgen

import (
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
    "en": {"name": "English", "native": "English", "dir": "ltr", "plural": ["one", "other"], "ordinal": ["one", "two", "few", "other"], "status": "complete"},
    "ar": {"name": "Arabic", "native": "العربية", "dir": "rtl", "plural": ["zero", "one", "two", "few", "many", "other"], "ordinal": ["other"], "status": "partial"}
  },
  "targets": {"ts": ["app"], "android": []}
}`

func fixture(t *testing.T) *catalog.Catalog {
	t.Helper()
	fsys := fstest.MapFS{
		"meta.json": {Data: []byte(meta)},
		"en/app.json": {Data: []byte(`{
  "count": "{count, plural, one {# app} other {# apps}}",
  "kind": "{kind, select, phone {Phone} tablet {Tablet} other {Device}}",
  "link": "Open <link>settings</link> on {when, date, short}",
  "quote": "Say \"hi\" it''s '</script>'",
  "title": "Apps"
}
`)},
		"en/other.json": {Data: []byte("{\n  \"x\": \"Not exported\"\n}\n")},
		"ar/app.json":   {Data: []byte("{\n  \"title\": \"التطبيقات\"\n}\n")},
	}
	c, problems := catalog.Load(fsys)
	if len(problems) > 0 {
		t.Fatalf("fixture: %v", problems)
	}
	return c
}

func TestRenderGolden(t *testing.T) {
	files := Render(fixture(t))
	if len(files) != 3 {
		t.Fatalf("files = %d, want 3", len(files))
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

func TestRenderDeterministic(t *testing.T) {
	c := fixture(t)
	a := Render(c)
	for range 20 {
		b := Render(c)
		for name := range a {
			if string(a[name]) != string(b[name]) {
				t.Fatalf("%s differs between runs", name)
			}
		}
	}
}

func TestTargetsFilter(t *testing.T) {
	files := Render(fixture(t))
	if strings.Contains(string(files["messages.ts"]), "other.x") {
		t.Fatal("namespace outside targets.ts exported")
	}
}
