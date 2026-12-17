package generate

import (
	"fmt"
	"slices"
	"strings"

	"github.com/tauweb/gotelegrambotapi/internal/schema"
)

// Only unions whose dispatch rules have been reviewed use generated wrappers.
// RichText and shape-only unions also need to allow non-tagged forms.
var typedUnions = map[string]string{
	"BackgroundFill": "type", "BackgroundType": "type", "BotCommandScope": "type",
	"ChatBoostSource": "source", "ChatMember": "status", "ChatShareTheme": "type", "EmojiType": "type",
	"InlineQueryResult": "type", "InputMedia": "type", "InputPaidMedia": "type", "InputPollMedia": "type",
	"InputPollOptionMedia": "type", "InputProfilePhoto": "type", "InputRichBlock": "type",
	"InputStoryContent": "type", "MediaGroupItem": "type", "MenuButton": "type", "MessageOrigin": "type",
	"OwnedGift": "type", "PaidMedia": "type", "PassportElementError": "source", "ReactionType": "type",
	"RevenueWithdrawalState": "type", "RichBlock": "type", "StoryAreaType": "type",
	"RichText": "type", "RichMessageMediaItem": "type", "TransactionPartner": "type", "WidgetQueryType": "type",
}

func renderDiscriminatedUnion(out *strings.Builder, union schema.Definition, all map[string]schema.Definition, tag string) error {
	if len(union.Variants) == 0 {
		return fmt.Errorf("a discriminated union must have variants")
	}
	groups := make(map[string][]schema.Definition)
	var keys []string
	seen := make(map[string]bool)
	for _, ref := range union.Variants {
		if seen[ref.Name] || ref.Array != 0 || len(ref.Variants) != 0 {
			return fmt.Errorf("%s: duplicate or unsupported variant %q", union.Name, ref.Name)
		}
		seen[ref.Name] = true
		variant, ok := all[ref.Name]
		if !ok {
			return fmt.Errorf("unknown variant %s", ref.Name)
		}
		var discriminator string
		for _, field := range variant.Fields {
			if field.Name == tag {
				discriminator = field.Literal
				break
			}
		}
		if discriminator == "" {
			return fmt.Errorf("%s is missing its documented %s literal", ref.Name, tag)
		}
		if _, exists := groups[discriminator]; !exists {
			keys = append(keys, discriminator)
		}
		groups[discriminator] = append(groups[discriminator], variant)
	}
	slices.Sort(keys)
	name := modelName(union.Name)
	fieldBinding := "_"
	for _, variants := range groups {
		if len(variants) > 1 {
			fieldBinding = "fields"
			break
		}
	}
	renderUnionWrapper(out, name, tag)
	fmt.Fprintf(out, "\nfunc (u *%s) UnmarshalJSON(data []byte) error {\nvar value %sVariant\n", name, name)
	if union.Name == "RichText" {
		fmt.Fprint(out, `
	switch variantShape(data) {
	case '"': return u.decodeVariant(data, new(RichTextPlain))
	case '[': return u.decodeVariant(data, new(RichTextSequence))
	}
`)
	}
	fmt.Fprintf(out, `
	%[1]s, kind, err := splitVariant(data, %[2]q)
	if err != nil { return err }
	switch kind {
`, fieldBinding, tag)
	for _, kind := range keys {
		variants := groups[kind]
		fmt.Fprintf(out, "case %q:\n", kind)
		if len(variants) == 1 {
			fmt.Fprintf(out, "value = new(%s)\n", modelName(variants[0].Name))
			continue
		}
		fieldNames, err := uniqueMediaTags(variants)
		if err != nil {
			return fmt.Errorf("%s: %w", kind, err)
		}
		fmt.Fprint(out, "switch chooseVariant(fields")
		for _, field := range fieldNames {
			fmt.Fprintf(out, ", %q", field)
		}
		fmt.Fprintln(out, ") {")
		for i, variant := range variants {
			fmt.Fprintf(out, "case %d: value = new(%s)\n", i, modelName(variant.Name))
		}
		fmt.Fprintln(out, "}")
	}
	fmt.Fprintln(out, "}\nreturn u.decodeVariant(data, value)\n}")
	for _, kind := range keys {
		for _, variant := range groups[kind] {
			fmt.Fprintf(out, "func (*%s) telegram%sType() string { return %q }\n", modelName(variant.Name), name, kind)
		}
	}
	return nil
}

func renderUnionWrapper(out *strings.Builder, name, tag string) {
	fmt.Fprintf(out, "\n// %s holds a documented Telegram variant or preserves an unknown JSON value.\n", name)
	writeModelNotes(out, name)
	writeReference(out, name)
	fmt.Fprintf(out, `
type %[1]s struct {
	value %[1]sVariant
	raw json.RawMessage
}

// %[1]sVariant is implemented by pointers to documented %[1]s variants.
type %[1]sVariant interface { telegram%[1]sType() string }

// New%[1]s wraps a known variant and applies its discriminator when required.
func New%[1]s(value %[1]sVariant) %[1]s { return %[1]s{value: value} }

// Variant returns the decoded known variant, or nil for an unknown variant.
func (u %[1]s) Variant() %[1]sVariant { return u.value }

// RawVariant returns a copy of the JSON for an unknown variant, or nil.
func (u %[1]s) RawVariant() json.RawMessage { return cloneVariant(u.raw) }

func (u %[1]s) MarshalJSON() ([]byte, error) {
	if u.value == nil { return marshalUnknownVariant(u.raw) }
	return marshalTaggedVariant(%[2]q, u.value.telegram%[1]sType(), u.value)
}

func (u *%[1]s) decodeVariant(data []byte, value %[1]sVariant) error {
	if value == nil { *u = %[1]s{raw: cloneVariant(data)}; return nil }
	if err := json.Unmarshal(data, value); err != nil { return err }
	*u = %[1]s{value: value}
	return nil
}
`, name, tag)
}

func uniqueMediaTags(variants []schema.Definition) ([]string, error) {
	var tags []string
	seen := map[string]bool{}
	for _, variant := range variants {
		var tag string
		for _, field := range variant.Fields {
			if !field.Optional && field.Name != "thumbnail_url" &&
				(strings.HasSuffix(field.Name, "_file_id") || strings.HasSuffix(field.Name, "_url")) {
				if tag != "" {
					return nil, fmt.Errorf("multiple media tags for %s", variant.Name)
				}
				tag = field.Name
			}
		}
		if tag == "" || seen[tag] {
			return nil, fmt.Errorf("no distinct media tag for %s", variant.Name)
		}
		seen[tag] = true
		tags = append(tags, tag)
	}
	return tags, nil
}
