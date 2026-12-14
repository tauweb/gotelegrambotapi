package generate

import (
	"fmt"
	"go/token"
	"strings"

	"github.com/tauweb/gotelegrambotapi/internal/schema"
)

type goTypes struct {
	definitions map[string]schema.Definition
	prefix      string
	model       string
}

func (g goTypes) fieldType(field schema.Field) (string, error) {
	if _, name := findFieldOverride(g.model, field.Name, fieldOverrides); name != "" {
		return applyFieldOverride(field, g.prefix, name)
	}
	if hasAll(field.Types, "Integer", "String") {
		return optional(g.prefix+"ChatID", field.Optional), nil
	}
	if hasAll(field.Types, "InputFile", "String") {
		// An attachment can replace this field on a multipart request.
		return "*string", nil
	}
	out, err := g.resolve(field.Types)
	return optional(out, canOmit(field)), err
}

func canOmit(field schema.Field) bool {
	return field.Optional || hasAll(field.Types, "InputFile", "String") ||
		len(field.Types) == 1 && field.Types[0].Name == "InputFile" && field.Types[0].Array == 0
}

func (g goTypes) resolve(refs []schema.TypeRef) (string, error) {
	switch {
	case len(refs) == 0:
		return "", fmt.Errorf("no type alternatives")
	case len(refs) > 1:
		if hasAll(refs, "Message", "True") {
			return g.prefix + "MessageOrTrue", nil
		}
		return "", fmt.Errorf("unreviewed union: %v", refs)
	}
	ref := refs[0]
	prefix := strings.Repeat("[]", ref.Array)
	if len(ref.Variants) != 0 {
		return "", fmt.Errorf("unreviewed array element union")
	}
	goName := map[string]string{
		"True": "bool", "Boolean": "bool", "Integer": "int64", "String": "string", "Float": "float64",
	}[ref.Name]
	if goName != "" {
		return prefix + goName, nil
	}
	def, ok := g.definitions[ref.Name]
	if !ok {
		return "", fmt.Errorf("unknown type %s", ref.Name)
	}
	if ref.Name != "InputFile" && len(def.Variants) == 0 && !def.Opaque {
		prefix += "*"
	}
	return prefix + g.prefix + modelName(ref.Name), nil
}

func optional(goName string, isOptional bool) string {
	if isOptional && !strings.HasPrefix(goName, "*") {
		return "*" + goName
	}
	return goName
}

func hasAll(refs []schema.TypeRef, a, b string) bool {
	return len(refs) == 2 && refs[0].Array == 0 && refs[1].Array == 0 &&
		(refs[0].Name == a && refs[1].Name == b || refs[0].Name == b && refs[1].Name == a)
}

func modelName(name string) string {
	if name == "MessageId" {
		return "MessageID"
	}
	return name
}

func exported(name string) string {
	initialisms := map[string]string{"id": "ID", "ids": "IDs", "url": "URL", "ip": "IP", "ipv6": "IPv6", "utc": "UTC", "html": "HTML", "json": "JSON", "api": "API"}
	var out strings.Builder
	for _, part := range strings.Split(name, "_") {
		if initial := initialisms[part]; initial != "" {
			out.WriteString(initial)
		} else if part != "" {
			out.WriteString(strings.ToUpper(part[:1]) + part[1:])
		}
	}
	return out.String()
}

func renderFields(out *strings.Builder, fields []schema.Field, types goTypes) error {
	used := make(map[string]bool)
	for _, field := range fields {
		name := exported(field.Name)
		if !token.IsIdentifier(name) || used[name] {
			return fmt.Errorf("invalid or duplicate Go field for %s", field.Name)
		}
		used[name] = true
		goType, err := types.fieldType(field)
		if err != nil {
			return fmt.Errorf("field %s: %w", field.Name, err)
		}
		tag := field.Name
		if canOmit(field) {
			tag += ",omitempty"
		}
		fmt.Fprintf(out, "%s %s `json:%q`\n", name, goType, tag)
	}
	return nil
}
