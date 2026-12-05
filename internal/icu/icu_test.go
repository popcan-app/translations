package icu

import (
	"errors"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name string
		in   string
		ok   bool
	}{
		{"plain", "Inbox", true},
		{"arg", "Hello, {name}", true},
		{"spaced arg", "Hello, { name }", true},
		{"number", "{n, number}", true},
		{"number style", "{n, number, percent}", true},
		{"bad style", "{n, number, ::compact}", false},
		{"date", "{d, date, short}", true},
		{"plural", "{count, plural, one {# app} other {# apps}}", true},
		{"plural exact", "{count, plural, =0 {No apps} one {# app} other {# apps}}", true},
		{"plural unknown category", "{count, plural, single {# app} other {# apps}}", false},
		{"plural no other", "{count, plural, one {# app}}", false},
		{"plural offset", "{count, plural, offset:1 other {#}}", false},
		{"duplicate case", "{count, plural, one {a} one {b} other {c}}", false},
		{"select", "{kind, select, phone {Phone} tablet-xl {Tablet} other {Device}}", true},
		{"selectordinal", "{n, selectordinal, one {#st} two {#nd} few {#rd} other {#th}}", true},
		{"nested", "{a, select, x {{count, plural, one {# x} other {# xs}}} other {none}}", true},
		{"tag", "Open <link>settings</link>", true},
		{"nested tags", "<b>Bold <i>both</i></b>", true},
		{"unclosed tag", "Open <link>settings", false},
		{"mismatched tag", "<b>x</i>", false},
		{"stray close", "x</b>", false},
		{"tag attrs", "<a href=x>y</a>", false},
		{"literal lt", "less < more", true},
		{"apostrophe", "It's fine", true},
		{"quoted brace", "'{' is a brace", true},
		{"double apostrophe", "It''s", true},
		{"unterminated quote", "'{ open", false},
		{"unclosed arg", "{name", false},
		{"stray close brace", "a } b", false},
		{"unknown type", "{x, choice, a {b}}", false},
		{"empty arg", "{}", false},
		{"bad arg name", "{1x}", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.in)
			if (err == nil) != tt.ok {
				t.Fatalf("Parse(%q) error = %v, want ok=%v", tt.in, err, tt.ok)
			}
		})
	}
}

func TestParseText(t *testing.T) {
	tests := []struct{ in, want string }{
		{"It's", "It's"},
		{"It''s", "It's"},
		{"'{x}' literal", "{x} literal"},
		{"a '<b>' c", "a <b> c"},
		{"'{it''s}'", "{it's}"},
	}
	for _, tt := range tests {
		m, err := Parse(tt.in)
		if err != nil {
			t.Fatalf("Parse(%q): %v", tt.in, err)
		}
		if len(m.Nodes) != 1 || m.Nodes[0].Text != tt.want {
			t.Fatalf("Parse(%q) = %+v, want text %q", tt.in, m.Nodes, tt.want)
		}
	}
}

func TestPound(t *testing.T) {
	m, err := Parse("{n, plural, one {{k, select, a {# a} other {# b}}} other {#}} and #")
	if err != nil {
		t.Fatal(err)
	}
	pounds := 0
	Walk(m.Nodes, func(n *Node) {
		if n.Kind == KindPound {
			pounds++
		}
	})
	if pounds != 3 {
		t.Fatalf("pounds = %d, want 3", pounds)
	}
}

func TestLimits(t *testing.T) {
	if _, err := Parse(strings.Repeat("a", MaxLen+1)); !errors.Is(err, ErrTooLong) {
		t.Fatalf("long: %v", err)
	}
	deep := strings.Repeat("{a, select, other {", MaxDepth+2) + "x" + strings.Repeat("}}", MaxDepth+2)
	if _, err := Parse(deep); !errors.Is(err, ErrTooDeep) {
		t.Fatalf("deep: %v", err)
	}
}

func TestSignature(t *testing.T) {
	tests := []struct {
		a, b  string
		equal bool
	}{
		{"{name} left", "Left: {name}", true},
		{"{count, plural, one {# app} other {# apps}}", "{count, plural, other {{count} apps}}", true},
		{"{count, plural, one {#} other {#}}", "{count}", false},
		{"{name}", "{other}", false},
		{"<b>x</b>", "x", false},
		{"<b>x</b> {n}", "{n} <b>y</b>", true},
		{"{k, select, a {A} other {O}}", "{k, select, a {AA} other {OO}}", true},
		{"{k, select, a {A} other {O}}", "{k, select, b {B} other {O}}", false},
		{"{d, date, short}", "{d, time, short}", true},
	}
	for _, tt := range tests {
		ma, err := Parse(tt.a)
		if err != nil {
			t.Fatal(err)
		}
		mb, err := Parse(tt.b)
		if err != nil {
			t.Fatal(err)
		}
		sa, err := ma.Signature()
		if err != nil {
			t.Fatal(err)
		}
		sb, err := mb.Signature()
		if err != nil {
			t.Fatal(err)
		}
		if sa.Equal(sb) != tt.equal {
			t.Fatalf("%q vs %q: equal = %v, want %v", tt.a, tt.b, !tt.equal, tt.equal)
		}
	}
}

func TestSignatureConflict(t *testing.T) {
	m, err := Parse("{n, number} {n, select, a {x} other {y}}")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.Signature(); !errors.Is(err, ErrConflict) {
		t.Fatalf("err = %v, want conflict", err)
	}
}

func FuzzParse(f *testing.F) {
	for _, s := range []string{
		"Inbox", "{name}", "{count, plural, =0 {none} one {# app} other {# apps}}",
		"<b>x</b>", "'{'", "{a, select, x {{n, selectordinal, one {#st} other {#th}}} other {}}",
		"{d, date, short}", "It''s",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		m, err := Parse(s)
		if err != nil {
			return
		}
		_, _ = m.Signature()
		_ = m.TopPlural()
	})
}
