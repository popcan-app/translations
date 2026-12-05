package catalog

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
)

const (
	MaxFileSize = 1 << 20
	MaxKeys     = 10000
)

var (
	ErrNotObject = errors.New("not a flat JSON object of strings")
	ErrDuplicate = errors.New("duplicate key")
	ErrTooLarge  = errors.New("file too large")
	ErrTooMany   = errors.New("too many keys")
)

var keyRe = regexp.MustCompile(`^[a-z][a-zA-Z0-9]*(\.[a-z][a-zA-Z0-9]*)*$`)

type Entry struct {
	Key   string
	Value string
}

type File struct {
	Entries []Entry
}

func (f *File) Map() map[string]string {
	m := make(map[string]string, len(f.Entries))
	for _, e := range f.Entries {
		m[e.Key] = e.Value
	}
	return m
}

func Decode(data []byte) (*File, error) {
	if len(data) > MaxFileSize {
		return nil, ErrTooLarge
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	tok, err := dec.Token()
	if err != nil || tok != json.Delim('{') {
		return nil, ErrNotObject
	}
	f := &File{}
	seen := map[string]bool{}
	for dec.More() {
		kt, err := dec.Token()
		if err != nil {
			return nil, ErrNotObject
		}
		key, ok := kt.(string)
		if !ok {
			return nil, ErrNotObject
		}
		vt, err := dec.Token()
		if err != nil {
			return nil, ErrNotObject
		}
		val, ok := vt.(string)
		if !ok {
			return nil, fmt.Errorf("%w: value of %q", ErrNotObject, key)
		}
		if seen[key] {
			return nil, fmt.Errorf("%w: %q", ErrDuplicate, key)
		}
		seen[key] = true
		if len(f.Entries) >= MaxKeys {
			return nil, ErrTooMany
		}
		f.Entries = append(f.Entries, Entry{Key: key, Value: val})
	}
	if tok, err := dec.Token(); err != nil || tok != json.Delim('}') {
		return nil, ErrNotObject
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, ErrNotObject
	}
	return f, nil
}

func Encode(entries []Entry) []byte {
	sorted := slices.Clone(entries)
	slices.SortFunc(sorted, func(a, b Entry) int { return strings.Compare(a.Key, b.Key) })
	var b bytes.Buffer
	b.WriteString("{")
	for i, e := range sorted {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString("\n  ")
		b.Write(quote(e.Key))
		b.WriteString(": ")
		b.Write(quote(e.Value))
	}
	if len(sorted) > 0 {
		b.WriteString("\n")
	}
	b.WriteString("}\n")
	return b.Bytes()
}

func quote(s string) []byte {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	return bytes.TrimSuffix(b.Bytes(), []byte("\n"))
}

func ValidKey(k string) bool {
	return len(k) <= 200 && keyRe.MatchString(k)
}
