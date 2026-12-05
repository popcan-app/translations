package catalog

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"

	"github.com/popcan-app/translations/internal/icu"
)

type Locale struct {
	Name    string   `json:"name"`
	Native  string   `json:"native"`
	Dir     string   `json:"dir"`
	Plural  []string `json:"plural"`
	Ordinal []string `json:"ordinal"`
	Status  string   `json:"status"`
}

type Targets struct {
	TS      []string `json:"ts"`
	Android []string `json:"android"`
}

type Meta struct {
	Source  string            `json:"source"`
	Locales map[string]Locale `json:"locales"`
	Targets Targets           `json:"targets"`
}

const (
	StatusComplete = "complete"
	StatusPartial  = "partial"
)

var (
	localeRe    = regexp.MustCompile(`^[a-z]{2,3}(-[A-Z][a-z]{3})?(-[A-Z]{2}|-[0-9]{3})?$`)
	namespaceRe = regexp.MustCompile(`^[a-z][a-z0-9]*$`)
)

func DecodeMeta(data []byte) (*Meta, error) {
	if len(data) > MaxFileSize {
		return nil, ErrTooLarge
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var m Meta
	if err := dec.Decode(&m); err != nil {
		return nil, fmt.Errorf("meta.json: %w", err)
	}
	if dec.More() {
		return nil, fmt.Errorf("meta.json: %w", ErrNotObject)
	}
	return &m, nil
}

func (m *Meta) LocaleCodes() []string {
	codes := make([]string, 0, len(m.Locales))
	for c := range m.Locales {
		codes = append(codes, c)
	}
	slices.Sort(codes)
	return codes
}

func (m *Meta) problems() []string {
	var out []string
	if _, ok := m.Locales[m.Source]; !ok {
		out = append(out, fmt.Sprintf("source locale %q is not in locales", m.Source))
	}
	for _, code := range m.LocaleCodes() {
		l := m.Locales[code]
		if !localeRe.MatchString(code) {
			out = append(out, fmt.Sprintf("locale %q is not a language[-Script][-REGION] tag", code))
		}
		if l.Name == "" || l.Native == "" {
			out = append(out, fmt.Sprintf("locale %q needs name and native", code))
		}
		if l.Dir != "ltr" && l.Dir != "rtl" {
			out = append(out, fmt.Sprintf("locale %q: dir must be ltr or rtl", code))
		}
		if l.Status != StatusComplete && l.Status != StatusPartial {
			out = append(out, fmt.Sprintf("locale %q: status must be complete or partial", code))
		}
		if code == m.Source && l.Status != StatusComplete {
			out = append(out, "the source locale must be complete")
		}
		for kind, cats := range map[string][]string{"plural": l.Plural, "ordinal": l.Ordinal} {
			if !slices.Contains(cats, "other") {
				out = append(out, fmt.Sprintf("locale %q: %s categories must include other", code, kind))
			}
			for i, c := range cats {
				if !slices.Contains(icu.PluralCategories, c) || slices.Index(cats, c) != i {
					out = append(out, fmt.Sprintf("locale %q: bad or repeated %s category %q", code, kind, c))
				}
			}
		}
	}
	slices.Sort(out)
	return out
}
