// Package i18n selects and renders plain-text translations from trusted catalogs.
package i18n

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"text/template"
)

// Messages maps language tags to message keys and Go text/template strings.
type Messages map[string]map[string]string

// Catalog is safe for concurrent use after construction.
type Catalog struct {
	fallback string
	locales  map[string]map[string]*template.Template
}

var ErrMissing = errors.New("i18n: translation not found")

func normalize(tag string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(tag), "_", "-"))
}

// New compiles trusted templates once and requires an explicit default language.
func New(fallback string, messages Messages) (*Catalog, error) {
	c := &Catalog{fallback: normalize(fallback), locales: make(map[string]map[string]*template.Template, len(messages))}
	for tag, entries := range messages {
		lang := normalize(tag)
		if lang == "" || len(entries) == 0 || c.locales[lang] != nil {
			return nil, fmt.Errorf("i18n: empty or duplicate locale %q", tag)
		}
		compiled := make(map[string]*template.Template, len(entries))
		for key, source := range entries {
			if strings.TrimSpace(key) == "" {
				return nil, fmt.Errorf("i18n: empty key in %q", tag)
			}
			t, err := template.New(key).Option("missingkey=error").Parse(source)
			if err != nil {
				return nil, fmt.Errorf("i18n: %s/%s: %w", lang, key, err)
			}
			compiled[key] = t
		}
		c.locales[lang] = compiled
	}
	if c.locales[c.fallback] == nil {
		return nil, fmt.Errorf("i18n: missing default locale %q", fallback)
	}
	return c, nil
}

// Load reads one JSON object in Messages format.
func Load(fallback string, r io.Reader) (*Catalog, error) {
	if r == nil {
		return nil, errors.New("i18n: missing reader")
	}
	d := json.NewDecoder(r)
	var messages Messages
	if err := d.Decode(&messages); err != nil {
		return nil, err
	}
	if err := d.Decode(new(json.RawMessage)); err != io.EOF {
		return nil, errors.New("i18n: unexpected trailing data")
	}
	return New(fallback, messages)
}

// Text tries the requested language, its parent tags, then the default.
// Pass nil for static messages. Output is plain text, without markup escaping.
func (c *Catalog) Text(language, key string, data any) (string, error) {
	var t *template.Template
	for tag := normalize(language); tag != ""; {
		t = c.locales[tag][key]
		if t != nil {
			break
		}
		i := strings.LastIndexByte(tag, '-')
		if i < 0 {
			break
		}
		tag = tag[:i]
	}
	if t == nil {
		t = c.locales[c.fallback][key]
	}
	if t == nil {
		return "", fmt.Errorf("%w: %s", ErrMissing, key)
	}
	var out bytes.Buffer
	if err := t.Execute(&out, data); err != nil {
		return "", err
	}
	return out.String(), nil
}
