package generate

import (
	"fmt"
	"slices"

	"github.com/tauweb/gotelegrambotapi/internal/schema"
)

type fieldKey struct {
	owner string
	field string
}

// These fields are strings on the wire and named types in the public SDK.
// The empty owner denotes a field with the same meaning across declarations.
var fieldOverrides = map[fieldKey]string{
	{"MessageEntity", "type"}:                "MessageEntityType",
	{"Sticker", "type"}:                      "StickerType",
	{"Poll", "type"}:                         "PollType",
	{"KeyboardButtonPollType", "type"}:       "PollType",
	{"sendPoll", "type"}:                     "PollType",
	{"Chat", "type"}:                         "ChatType",
	{"ChatFullInfo", "type"}:                 "ChatType",
	{"setMySettings", "callback_query_mode"}: "CallbackQueryMode",
	{"StickerSet", "sticker_type"}:           "StickerType",
	{"createNewStickerSet", "sticker_type"}:  "StickerType",
	{"uploadStickerFile", "sticker_format"}:  "StickerFormat",
	{"InputSticker", "format"}:               "StickerFormat",
	{"sendChatAction", "action"}:             "ChatAction",
	{"KeyboardButton", "style"}:              "ButtonStyle",
	{"InlineKeyboardButton", "style"}:        "ButtonStyle",
	{"", "parse_mode"}:                       "ParseMode",
	{"", "custom_description_parse_mode"}:    "ParseMode",
	{"", "description_parse_mode"}:           "ParseMode",
	{"", "explanation_parse_mode"}:           "ParseMode",
	{"", "question_parse_mode"}:              "ParseMode",
	{"", "quote_parse_mode"}:                 "ParseMode",
	{"", "text_parse_mode"}:                  "ParseMode",
}

func findFieldOverride(owner, field string, rules map[fieldKey]string) (fieldKey, string) {
	key := fieldKey{owner, field}
	if name, ok := rules[key]; ok {
		return key, name
	}
	key = fieldKey{field: field}
	return key, rules[key]
}

func applyFieldOverride(field schema.Field, prefix, name string) (string, error) {
	if len(field.Types) != 1 || field.Types[0].Name != "String" ||
		field.Types[0].Array != 0 || len(field.Types[0].Variants) != 0 {
		return "", fmt.Errorf("override to %s requires a scalar String", name)
	}
	return optional(prefix+name, field.Optional), nil
}

func checkFieldOverrides(definitions []schema.Definition, rules map[fieldKey]string) error {
	used := make(map[fieldKey]bool, len(rules))
	for _, def := range definitions {
		if def.Opaque || len(def.Variants) != 0 || def.Name == "InputFile" {
			continue
		}
		for _, field := range def.Fields {
			key, name := findFieldOverride(def.Name, field.Name, rules)
			if name == "" {
				continue
			}
			if _, err := applyFieldOverride(field, "", name); err != nil {
				return fmt.Errorf("%s.%s: %w", def.Name, field.Name, err)
			}
			used[key] = true
		}
	}
	var missing []string
	for key := range rules {
		if !used[key] {
			owner := key.owner
			if owner == "" {
				owner = "*"
			}
			missing = append(missing, owner+"."+key.field)
		}
	}
	if len(missing) > 0 {
		slices.Sort(missing)
		return fmt.Errorf("unused field overrides: %v", missing)
	}
	return nil
}
