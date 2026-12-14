package generate

import (
	"fmt"
	"strings"

	"github.com/tauweb/gotelegrambotapi/internal/schema"
)

func renderShapeUnion(out *strings.Builder, union schema.Definition, all map[string]schema.Definition) error {
	name := modelName(union.Name)
	if len(union.Variants) == 0 {
		return fmt.Errorf("a shape union must have documented variants")
	}
	renderUnionWrapper(out, name, "")
	fmt.Fprintf(out, `
func (u *%[1]s) UnmarshalJSON(data []byte) error {
	fields, _, err := splitVariant(data, "")
	if err != nil { return err }
	var value %[1]sVariant
`, name)
	switch union.Name {
	case "MaybeInaccessibleMessage":
		if len(union.Variants) != 2 || union.Variants[0].Name != "Message" || union.Variants[1].Name != "InaccessibleMessage" {
			return fmt.Errorf("review message accessibility rules for changed variants")
		}
		fmt.Fprint(out, `
		switch messageDateShape(fields["date"]) {
		case 0: value = new(InaccessibleMessage)
		case 1: value = new(Message)
		}
`)
	case "InputMessageContent", "ReplyMarkup":
		fmt.Fprint(out, "switch chooseShape(fields")
		for _, ref := range union.Variants {
			def := all[ref.Name]
			var required []string
			for _, field := range def.Fields {
				if !field.Optional {
					required = append(required, fmt.Sprintf("%q", field.Name))
				}
			}
			if len(required) == 0 {
				return fmt.Errorf("no required keys for %s", ref.Name)
			}
			fmt.Fprintf(out, ", []string{%s}", strings.Join(required, ","))
		}
		fmt.Fprintln(out, ") {")
		for i, ref := range union.Variants {
			fmt.Fprintf(out, "case %d: value = new(%s)\n", i, modelName(ref.Name))
		}
		fmt.Fprintln(out, "}")
	default:
		return fmt.Errorf("no reviewed rules for %s", union.Name)
	}
	fmt.Fprintln(out, "return u.decodeVariant(data, value)\n}")
	for _, ref := range union.Variants {
		fmt.Fprintf(out, "func (*%s) telegram%sType() string { return \"\" }\n", modelName(ref.Name), name)
	}
	return nil
}
