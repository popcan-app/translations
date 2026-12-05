package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRepositoryIsClean(t *testing.T) {
	var out, errOut bytes.Buffer
	if err := run([]string{"-root", "../..", "check"}, &out, &errOut); err != nil {
		t.Fatalf("check failed:\n%s", errOut.String())
	}
}

func write(t *testing.T, root, name, data string) {
	t.Helper()
	p := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

const meta = `{"source": "en", "locales": {"en": {"name": "English", "native": "English", "dir": "ltr", "plural": ["one", "other"], "ordinal": ["other"], "status": "complete"}}, "targets": {"ts": ["*"], "android": ["app"]}}`

func TestFmtGenCheck(t *testing.T) {
	root := t.TempDir()
	write(t, root, "locales/meta.json", meta)
	write(t, root, "locales/en/app.json", `{"title": "Apps", "count": "{n, plural, one {# app} other {# apps}}"}`)
	var out, errOut bytes.Buffer
	if err := run([]string{"-root", root, "check"}, &out, &errOut); err == nil || !strings.Contains(errOut.String(), "canonical") {
		t.Fatalf("check on unformatted files: %v\n%s", err, errOut.String())
	}
	errOut.Reset()
	if err := run([]string{"-root", root, "fmt"}, &out, &errOut); err != nil {
		t.Fatal(err, errOut.String())
	}
	if err := run([]string{"-root", root, "check"}, &out, &errOut); err == nil || !strings.Contains(errOut.String(), "stale") {
		t.Fatalf("check without gen: %v\n%s", err, errOut.String())
	}
	errOut.Reset()
	write(t, root, "gen/ts/locales/xx.ts", "stale")
	if err := run([]string{"-root", root, "gen"}, &out, &errOut); err != nil {
		t.Fatal(err, errOut.String())
	}
	if _, err := os.Stat(filepath.Join(root, "gen/ts/locales/xx.ts")); !os.IsNotExist(err) {
		t.Fatal("gen kept a stale file")
	}
	out.Reset()
	if err := run([]string{"-root", root, "check"}, &out, &errOut); err != nil {
		t.Fatal(err, errOut.String())
	}
	if !strings.Contains(out.String(), "2 messages ok") {
		t.Fatalf("check output %q", out.String())
	}
	out.Reset()
	if err := run([]string{"-root", root, "keys"}, &out, &errOut); err != nil || out.String() != "app.count\napp.title\n" {
		t.Fatalf("keys = %q, %v", out.String(), err)
	}
	write(t, root, "gen/android/values/translations.xml", "edited")
	if err := run([]string{"-root", root, "check"}, &out, &errOut); err == nil {
		t.Fatal("check accepted a hand-edited generated file")
	}
}

func TestUsage(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{{}, {"nope"}, {"check", "extra"}} {
		if err := run(args, &out, &errOut); err == nil {
			t.Fatalf("run(%v) succeeded", args)
		}
	}
}
