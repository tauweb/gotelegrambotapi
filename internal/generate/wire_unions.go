package generate

import (
	"fmt"
	"slices"

	"github.com/tauweb/gotelegrambotapi/internal/schema"
)

func withWireUnions(input []schema.Definition) ([]schema.Definition, error) {
	definitions, err := withMediaGroupSubset(input)
	if err != nil {
		return nil, err
	}
	markup := []schema.TypeRef{
		{Name: "ForceReply"}, {Name: "InlineKeyboardMarkup"}, {Name: "ReplyKeyboardMarkup"}, {Name: "ReplyKeyboardRemove"},
	}
	var richMedia []schema.TypeRef
	markupFields := 0
	for i, def := range definitions {
		fields := slices.Clone(def.Fields)
		for j, field := range fields {
			switch {
			case def.Kind == "method" && field.Name == "reply_markup" && len(field.Types) > 1:
				if !sameAlternatives(field.Types, markup) {
					return nil, fmt.Errorf("%s.reply_markup has unreviewed alternatives", def.Name)
				}
				fields[j].Types = []schema.TypeRef{{Name: "ReplyMarkup"}}
				markupFields++
			case def.Name == "InputRichMessageMedia" && field.Name == "media":
				if len(field.Types) < 2 {
					return nil, fmt.Errorf("InputRichMessageMedia.media no longer has documented alternatives")
				}
				richMedia = field.Types
				fields[j].Types = []schema.TypeRef{{Name: "RichMessageMediaItem"}}
			}
		}
		definitions[i].Fields = fields
	}
	if markupFields == 0 || len(richMedia) == 0 {
		return nil, fmt.Errorf("schema is missing reply markup or rich message media unions")
	}
	return append(definitions,
		schema.Definition{Name: "ReplyMarkup", Kind: "type", Variants: markup},
		schema.Definition{Name: "RichMessageMediaItem", Kind: "type", Variants: richMedia},
	), nil
}

func sameAlternatives(got, expected []schema.TypeRef) bool {
	if len(got) != len(expected) {
		return false
	}
	seen := make(map[string]bool, len(got))
	for _, ref := range got {
		if ref.Array != 0 || len(ref.Variants) != 0 {
			return false
		}
		seen[ref.Name] = true
	}
	for _, ref := range expected {
		if !seen[ref.Name] {
			return false
		}
	}
	return true
}
