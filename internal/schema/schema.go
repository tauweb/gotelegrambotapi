// Package schema extracts structural information from individual Bot API pages.
package schema

import (
	"fmt"
	"regexp"
	"strings"
)

type TypeRef struct {
	Name     string    `json:"name,omitempty"`
	Array    int       `json:"array,omitempty"`
	Variants []TypeRef `json:"variants,omitempty"`
}

type Field struct {
	Name     string    `json:"name"`
	Types    []TypeRef `json:"types"`
	Optional bool      `json:"optional,omitempty"`
	Literal  string    `json:"literal,omitempty"`
}

type Definition struct {
	Name      string    `json:"name"`
	Kind      string    `json:"kind"`
	Fields    []Field   `json:"fields,omitempty"`
	Returns   []TypeRef `json:"returns,omitempty"`
	Variants  []TypeRef `json:"variants,omitempty"`
	Opaque    bool      `json:"opaque,omitempty"`
	Empty     bool      `json:"empty,omitempty"`
	Multipart bool      `json:"multipart,omitempty"`
	SHA256    string    `json:"sha256,omitempty"`
}

var (
	typeLink = regexp.MustCompile(`\[([A-Za-z][A-Za-z0-9]*)\]\(/bots/api/types/[a-z0-9]+\.md\)`)
	typeName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]*$`)
	jsonName = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	variant  = regexp.MustCompile(`^[-*] (\[[A-Za-z][A-Za-z0-9]*\]\(/bots/api/types/[a-z0-9]+\.md\))$`)
)

// Parse extracts a method or a type. Ambiguous return prose and undocumented
// type shapes are errors unless explicitly reviewed in overrides.
func Parse(name, kind string, data []byte, override Override) (Definition, error) {
	lines := strings.Split(string(data), "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "# "+name {
		return Definition{}, fmt.Errorf("unexpected heading for %s", name)
	}
	multipart := strings.Contains(string(data), "attach://") || strings.Contains(string(data), "multipart/form-data")
	def := Definition{Name: name, Kind: kind, Multipart: multipart}
	if kind != "method" && kind != "type" {
		return Definition{}, fmt.Errorf("%s: invalid kind %q", name, kind)
	}
	fields, hasTable, err := parseFields(lines, kind == "method")
	if err != nil {
		return Definition{}, fmt.Errorf("%s: %w", name, err)
	}
	def.Fields = fields
	if kind == "method" {
		if !hasTable && !noParameters(string(data)) && !override.NoParameters {
			return Definition{}, fmt.Errorf("%s: parameter table not found; review no_parameters override", name)
		}
		returns := override.Returns
		if returns == "" {
			returns = documentedReturn(lines)
		}
		if returns == "" {
			return Definition{}, fmt.Errorf("%s: ambiguous return type; review returns override", name)
		}
		def.Returns, err = parseTypes(returns)
	} else if !hasTable {
		def.Variants, err = variantsFrom(lines)
		def.Empty = len(def.Variants) == 0 && strings.Contains(strings.ToLower(string(data)), "currently holds no information")
		if err == nil && len(def.Variants) == 0 && !def.Empty && !override.Opaque {
			return Definition{}, fmt.Errorf("%s: undocumented type shape; review opaque override", name)
		}
		def.Opaque = len(def.Variants) == 0 && !def.Empty
	}
	if err != nil {
		return Definition{}, fmt.Errorf("%s: %w", name, err)
	}
	return def, nil
}

// Override records decisions that cannot reliably be derived from prose.
type Override struct {
	Returns      string `json:"returns,omitempty"`
	NoParameters bool   `json:"no_parameters,omitempty"`
	Opaque       bool   `json:"opaque,omitempty"`
}

func parseTypes(value string) ([]TypeRef, error) {
	value = strings.TrimSpace(strings.NewReplacer("*", "", "<br>", " ", "<br/>", " ").Replace(typeLink.ReplaceAllString(value, "$1")))
	if list, ok := strings.CutPrefix(value, "Array of "); ok && strings.Contains(list, ",") {
		names := strings.Split(strings.ReplaceAll(list, " and ", ","), ",")
		items := make([]TypeRef, 0, len(names))
		for _, name := range names {
			name = strings.TrimSpace(name)
			if !typeName.MatchString(name) {
				return nil, fmt.Errorf("unsupported array element %q", name)
			}
			items = append(items, TypeRef{Name: name})
		}
		return []TypeRef{{Array: 1, Variants: items}}, nil
	}
	var refs []TypeRef
	for _, entry := range strings.Split(value, " or ") {
		entry = strings.TrimSpace(entry)
		ref := TypeRef{}
		for strings.HasPrefix(entry, "Array of ") {
			ref.Array++
			entry = strings.TrimSpace(strings.TrimPrefix(entry, "Array of "))
		}
		if entry == "Float number" {
			entry = "Float"
		}
		if !typeName.MatchString(entry) {
			return nil, fmt.Errorf("unsupported type expression %q", value)
		}
		ref.Name = entry
		refs = append(refs, ref)
	}
	return refs, nil
}

func variantsFrom(lines []string) ([]TypeRef, error) {
	var variants []TypeRef
	seen := map[string]bool{}
	for _, line := range lines {
		match := variant.FindStringSubmatch(strings.TrimSpace(line))
		if match == nil {
			continue
		}
		refs, err := parseTypes(match[1])
		if err != nil {
			return nil, err
		}
		ref := refs[0]
		if seen[ref.Name] {
			return nil, fmt.Errorf("duplicate variant %s", ref.Name)
		}
		seen[ref.Name] = true
		variants = append(variants, ref)
	}
	return variants, nil
}
