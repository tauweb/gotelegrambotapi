package generate

import (
	"fmt"
	"strings"

	"github.com/tauweb/gotelegrambotapi/internal/schema"
)

func renderModel(out *strings.Builder, def schema.Definition, all map[string]schema.Definition) error {
	name := modelName(def.Name)
	if def.Name == "InputFile" {
		fmt.Fprintln(out, "\n// InputFile is an attach:// reference to a file in a multipart request.")
		writeReference(out, def.Name)
		fmt.Fprintln(out, "type InputFile string")
		return nil
	}
	if def.Name == "InputMessageContent" || def.Name == "MaybeInaccessibleMessage" || def.Name == "ReplyMarkup" {
		return renderShapeUnion(out, def, all)
	}
	if tag := typedUnions[def.Name]; tag != "" {
		return renderDiscriminatedUnion(out, def, all, tag)
	}
	if def.Opaque || len(def.Variants) != 0 {
		return fmt.Errorf("unreviewed model shape")
	}
	fmt.Fprintf(out, "\n// %s represents the Telegram Bot API %s object.\n", name, def.Name)
	writeModelNotes(out, def.Name)
	writeReference(out, def.Name)
	fmt.Fprintf(out, "type %s struct {\n", name)
	if err := renderFields(out, def.Fields, goTypes{definitions: all, model: def.Name}); err != nil {
		return err
	}
	if def.Name == "Update" {
		fmt.Fprintln(out, "unknownFields map[string]json.RawMessage")
	}
	fmt.Fprintln(out, "}")
	if def.Name == "Update" {
		renderUpdateCodec(out, def.Fields)
	}
	return nil
}

func renderMethod(out *strings.Builder, def schema.Definition, all map[string]schema.Definition) error {
	method := strings.ToUpper(def.Name[:1]) + def.Name[1:]
	types := goTypes{definitions: all, prefix: "models.", model: def.Name}
	result, err := types.resolve(def.Returns)
	if err != nil {
		return err
	}
	upload, required := def.Multipart, false
	for _, field := range def.Fields {
		upload = upload || usesUpload(field.Types, all, make(map[string]bool))
		required = required || !field.Optional
	}
	hasParams := len(def.Fields) > 0
	params := "nil"
	if hasParams {
		fmt.Fprintf(out, "\n// %sParams contains the parameters accepted by %s.\n", method, def.Name)
		writeReference(out, def.Name)
		fmt.Fprintf(out, "type %sParams struct {\n", method)
		if err := renderFields(out, def.Fields, types); err != nil {
			return err
		}
		fmt.Fprintln(out, "}")
		params = "params"
	}
	fmt.Fprintf(out, "\n// %s calls the Telegram Bot API %s method.\n", method, def.Name)
	fmt.Fprintf(out, "// Telegram's success envelope contains %s in the result field.\n", telegramResult(def.Returns))
	if hasAll(def.Returns, "Message", "True") {
		fmt.Fprintln(out, "// Inspect MessageOrTrue.Message or MessageOrTrue.True for the returned alternative.")
	}
	writeReference(out, def.Name)
	fmt.Fprintf(out, "func (c *Client) %s(ctx context.Context", method)
	if hasParams {
		fmt.Fprintf(out, ", params *%sParams", method)
	}
	if upload {
		fmt.Fprint(out, ", attachments ...Attachment")
	}
	fmt.Fprintf(out, ") (%s, error) {\nvar result %s\n", result, result)
	if required {
		fmt.Fprintf(out, "if params == nil { return result, missingParams(%q) }\n", def.Name)
	} else if hasParams {
		fmt.Fprintf(out, "if params == nil { params = new(%sParams) }\n", method)
	}
	renderParseDefault(out, def.Fields)
	if upload {
		fmt.Fprintf(out, "err := c.callWithAttachments(ctx, %q, %s, &result, attachments)\n", def.Name, params)
	} else {
		fmt.Fprintf(out, "err := c.Call(ctx, %q, %s, &result)\n", def.Name, params)
	}
	fmt.Fprintln(out, "return result, err\n}")
	return nil
}

func usesUpload(refs []schema.TypeRef, all map[string]schema.Definition, seen map[string]bool) bool {
	for _, ref := range refs {
		if ref.Name == "InputFile" || usesUpload(ref.Variants, all, seen) {
			return true
		}
		if seen[ref.Name] {
			continue
		}
		seen[ref.Name] = true
		def, ok := all[ref.Name]
		if !ok {
			continue
		}
		if def.Multipart {
			return true
		}
		if usesUpload(def.Variants, all, seen) {
			return true
		}
		for _, field := range def.Fields {
			if usesUpload(field.Types, all, seen) {
				return true
			}
		}
	}
	return false
}

// Apply defaults before either JSON or multipart encoding without changing caller data.
func renderParseDefault(out *strings.Builder, fields []schema.Field) {
	var mode bool
	var guard string
	for _, f := range fields {
		switch f.Name {
		case "parse_mode":
			mode = true
		case "text":
			guard = "params.Entities == nil"
			if f.Optional {
				guard += " && params.Text != nil"
			}
		case "caption":
			guard = "params.CaptionEntities == nil && params.Caption != nil"
		}
	}
	if mode && guard != "" {
		fmt.Fprintf(out, "if c.parseMode != \"\" && params.ParseMode == nil && %s { p := *params; mode := c.parseMode; p.ParseMode = &mode; params = &p }\n", guard)
	}
}
