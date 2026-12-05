package catalog

import (
	"strings"
	"testing"
	"testing/fstest"
)

const metaEnDe = `{
  "source": "en",
  "locales": {
    "en": {"name": "English", "native": "English", "dir": "ltr", "plural": ["one", "other"], "ordinal": ["one", "two", "few", "other"], "status": "complete"},
    "de": {"name": "German", "native": "Deutsch", "dir": "ltr", "plural": ["one", "other"], "ordinal": ["other"], "status": "complete"}
  },
  "targets": {"ts": ["*"], "android": ["app"]}
}`

const enApp = `{
  "count": "{count, plural, one {# app} other {# apps}}",
  "greeting": "Hello, {name}",
  "title": "Apps"
}
`

const deApp = `{
  "count": "{count, plural, one {# App} other {# Apps}}",
  "greeting": "Hallo, {name}",
  "title": "Apps"
}
`

func base() fstest.MapFS {
	return fstest.MapFS{
		"meta.json":   {Data: []byte(metaEnDe)},
		"en/app.json": {Data: []byte(enApp)},
		"de/app.json": {Data: []byte(deApp)},
	}
}

func TestLoadValid(t *testing.T) {
	c, problems := Load(base())
	if len(problems) > 0 {
		t.Fatalf("problems: %v", problems)
	}
	ns := c.Locales["de"]["app"]
	if m, ok := ns.Lookup("greeting"); !ok || m.Text != "Hallo, {name}" {
		t.Fatalf("lookup = %+v %v", m, ok)
	}
}

func TestLoadProblems(t *testing.T) {
	tests := []struct {
		name  string
		edit  func(fstest.MapFS)
		wants string
	}{
		{"missing key", func(f fstest.MapFS) {
			f["de/app.json"] = &fstest.MapFile{Data: []byte("{\n  \"count\": \"{count, plural, one {# App} other {# Apps}}\",\n  \"title\": \"Apps\"\n}\n")}
		}, "greeting: missing"},
		{"unused key", func(f fstest.MapFS) {
			f["de/app.json"] = &fstest.MapFile{Data: []byte(strings.Replace(deApp, "\"title\": \"Apps\"", "\"title\": \"Apps\",\n  \"zebra\": \"Zebra\"", 1))}
		}, "zebra: unused"},
		{"placeholder renamed", func(f fstest.MapFS) {
			f["de/app.json"] = &fstest.MapFile{Data: []byte(strings.Replace(deApp, "{name}", "{nom}", 1))}
		}, "arguments or tags differ"},
		{"plural flattened", func(f fstest.MapFS) {
			f["de/app.json"] = &fstest.MapFile{Data: []byte(strings.Replace(deApp, "{count, plural, one {# App} other {# Apps}}", "{count, number} Apps", 1))}
		}, "whole-message plural"},
		{"duplicate", func(f fstest.MapFS) {
			f["en/app.json"] = &fstest.MapFile{Data: []byte(`{"a": "x", "a": "y"}`)}
		}, "duplicate key"},
		{"unsorted", func(f fstest.MapFS) {
			f["en/app.json"] = &fstest.MapFile{Data: []byte("{\n  \"title\": \"Apps\",\n  \"count\": \"{count, plural, one {# app} other {# apps}}\",\n  \"greeting\": \"Hello, {name}\"\n}\n")}
		}, "canonical form"},
		{"bad syntax", func(f fstest.MapFS) {
			f["en/app.json"] = &fstest.MapFile{Data: []byte(strings.Replace(enApp, "Hello, {name}", "Hello, {name", 1))}
		}, "syntax error"},
		{"bad key", func(f fstest.MapFS) {
			f["en/x.json"] = &fstest.MapFile{Data: []byte("{\n  \"Bad_key\": \"x\"\n}\n")}
		}, "bad key"},
		{"key and group", func(f fstest.MapFS) {
			f["en/x.json"] = &fstest.MapFile{Data: []byte("{\n  \"a\": \"x\",\n  \"a.b\": \"y\"\n}\n")}
		}, "also a group"},
		{"trailing space", func(f fstest.MapFS) {
			f["en/x.json"] = &fstest.MapFile{Data: []byte("{\n  \"a\": \"x \"\n}\n")}
		}, "whitespace"},
		{"bidi", func(f fstest.MapFS) {
			f["en/x.json"] = &fstest.MapFile{Data: []byte("{\n  \"a\": \"x\\u202ey\"\n}\n")}
		}, "bidi"},
		{"control", func(f fstest.MapFS) {
			f["en/x.json"] = &fstest.MapFile{Data: []byte("{\n  \"a\": \"x\\u0007y\"\n}\n")}
		}, "control"},
		{"empty", func(f fstest.MapFS) {
			f["en/x.json"] = &fstest.MapFile{Data: []byte("{\n  \"a\": \"\"\n}\n")}
		}, "empty message"},
		{"plural category foreign to locale", func(f fstest.MapFS) {
			f["en/x.json"] = &fstest.MapFile{Data: []byte("{\n  \"a\": \"{n, plural, one {#} few {#} other {#}}\"\n}\n")}
		}, "not used by this locale"},
		{"plural category missing", func(f fstest.MapFS) {
			f["en/x.json"] = &fstest.MapFile{Data: []byte("{\n  \"a\": \"{n, plural, other {#}}\"\n}\n")}
		}, "lacks the \"one\" category"},
		{"ordinal per locale", func(f fstest.MapFS) {
			f["en/x.json"] = &fstest.MapFile{Data: []byte("{\n  \"a\": \"{n, selectordinal, one {#st} two {#nd} few {#rd} other {#th}}\"\n}\n")}
			f["de/x.json"] = &fstest.MapFile{Data: []byte("{\n  \"a\": \"{n, selectordinal, one {#.} other {#.}}\"\n}\n")}
		}, "selectordinal category \"one\" is not used"},
		{"namespace missing", func(f fstest.MapFS) {
			delete(f, "de/app.json")
		}, "de/app.json: missing"},
		{"namespace unknown", func(f fstest.MapFS) {
			f["de/extra.json"] = &fstest.MapFile{Data: []byte("{}\n")}
		}, "does not exist in en"},
		{"notes in translation", func(f fstest.MapFS) {
			f["de/app.notes.json"] = &fstest.MapFile{Data: []byte("{}\n")}
		}, "notes belong to the source"},
		{"note for missing key", func(f fstest.MapFS) {
			f["en/app.notes.json"] = &fstest.MapFile{Data: []byte("{\n  \"nope\": \"x\"\n}\n")}
		}, "note for a key that does not exist"},
		{"unknown directory", func(f fstest.MapFS) {
			f["fr/app.json"] = &fstest.MapFile{Data: []byte(deApp)}
		}, "not a locale directory"},
		{"unexpected file", func(f fstest.MapFS) {
			f["en/readme.txt"] = &fstest.MapFile{Data: []byte("x")}
		}, "unexpected file"},
		{"unknown target", func(f fstest.MapFS) {
			f["meta.json"] = &fstest.MapFile{Data: []byte(strings.Replace(metaEnDe, `["app"]`, `["nope"]`, 1))}
		}, "targets.android names namespace \"nope\""},
		{"tag removed", func(f fstest.MapFS) {
			f["en/x.json"] = &fstest.MapFile{Data: []byte("{\n  \"a\": \"Open <b>now</b>\"\n}\n")}
			f["de/x.json"] = &fstest.MapFile{Data: []byte("{\n  \"a\": \"Jetzt offen\"\n}\n")}
		}, "arguments or tags differ"},
		{"not strings", func(f fstest.MapFS) {
			f["en/x.json"] = &fstest.MapFile{Data: []byte(`{"a": {"b": "c"}}`)}
		}, "flat JSON object"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := base()
			tt.edit(f)
			_, problems := Load(f)
			for _, p := range problems {
				if strings.Contains(p.String(), tt.wants) {
					return
				}
			}
			t.Fatalf("no problem containing %q in %v", tt.wants, problems)
		})
	}
}

func TestSeparatorKeepsSpaces(t *testing.T) {
	f := base()
	sep := &fstest.MapFile{Data: []byte("{\n  \"list.separator\": \" · \",\n  \"listSeparator\": \", \"\n}\n")}
	f["en/sep.json"], f["de/sep.json"] = sep, sep
	if _, problems := Load(f); len(problems) > 0 {
		t.Fatalf("separator: %v", problems)
	}
}

func TestPartialLocale(t *testing.T) {
	f := base()
	f["meta.json"] = &fstest.MapFile{Data: []byte(strings.Replace(metaEnDe, `"ordinal": ["other"], "status": "complete"`, `"ordinal": ["other"], "status": "partial"`, 1))}
	f["de/app.json"] = &fstest.MapFile{Data: []byte("{\n  \"title\": \"Apps\"\n}\n")}
	if _, problems := Load(f); len(problems) > 0 {
		t.Fatalf("partial locale: %v", problems)
	}
}

func TestMetaProblems(t *testing.T) {
	tests := []struct{ name, from, to, wants string }{
		{"source", `"source": "en"`, `"source": "fr"`, "source locale"},
		{"code", `"de": {`, `"DE": {`, "language"},
		{"dir", `"dir": "ltr", "plural": ["one", "other"], "ordinal": ["other"]`, `"dir": "up", "plural": ["one", "other"], "ordinal": ["other"]`, "dir must be"},
		{"other", `"ordinal": ["other"]`, `"ordinal": ["one"]`, "must include other"},
		{"unknown field", `"source": "en"`, `"source": "en", "x": 1`, "unknown field"},
		{"status", `"ordinal": ["other"], "status": "complete"`, `"ordinal": ["other"], "status": "done"`, "status must be"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := base()
			f["meta.json"] = &fstest.MapFile{Data: []byte(strings.Replace(metaEnDe, tt.from, tt.to, 1))}
			_, problems := Load(f)
			for _, p := range problems {
				if strings.Contains(p.String(), tt.wants) {
					return
				}
			}
			t.Fatalf("no problem containing %q in %v", tt.wants, problems)
		})
	}
}

func TestEncodeRoundTrip(t *testing.T) {
	in := []Entry{{"b", "B <x> & \"q\""}, {"a", "A"}}
	out := Encode(in)
	want := "{\n  \"a\": \"A\",\n  \"b\": \"B <x> & \\\"q\\\"\"\n}\n"
	if string(out) != want {
		t.Fatalf("Encode = %q, want %q", out, want)
	}
	f, err := Decode(out)
	if err != nil || len(f.Entries) != 2 || f.Entries[1].Value != in[0].Value {
		t.Fatalf("Decode = %+v, %v", f, err)
	}
	if string(Encode(nil)) != "{}\n" {
		t.Fatal("empty encode")
	}
}

func TestDecodeLimits(t *testing.T) {
	big := make([]byte, MaxFileSize+1)
	if _, err := Decode(big); err == nil {
		t.Fatal("oversized file accepted")
	}
	for _, s := range []string{``, `[]`, `{"a": 1}`, `{"a": "b"} {}`, `{"a": "b"`, `"x"`} {
		if _, err := Decode([]byte(s)); err == nil {
			t.Fatalf("Decode(%q) accepted", s)
		}
	}
}

func FuzzDecode(f *testing.F) {
	f.Add([]byte(enApp))
	f.Add([]byte(`{"a": "x", "a": "y"}`))
	f.Add([]byte(`{}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		file, err := Decode(data)
		if err != nil {
			return
		}
		again, err := Decode(Encode(file.Entries))
		if err != nil || len(again.Entries) != len(file.Entries) {
			t.Fatalf("round trip failed: %v", err)
		}
	})
}

func FuzzLoad(f *testing.F) {
	f.Add([]byte(enApp), []byte(deApp))
	f.Fuzz(func(t *testing.T, en, de []byte) {
		fsys := base()
		fsys["en/app.json"] = &fstest.MapFile{Data: en}
		fsys["de/app.json"] = &fstest.MapFile{Data: de}
		_, _ = Load(fsys)
	})
}
