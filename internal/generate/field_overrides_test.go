package generate

import (
	"strings"
	"testing"

	"github.com/tauweb/gotelegrambotapi/internal/schema"
)

func TestFieldOverridesRejectMissingAndChangedFields(t *testing.T) {
	rules := map[fieldKey]string{{"KeyboardButton", "style"}: "ButtonStyle"}
	for _, tt := range []struct {
		field schema.Field
		want  string
	}{
		{schema.Field{Name: "style", Types: []schema.TypeRef{{Name: "String"}}}, ""},
		{schema.Field{Name: "renamed", Types: []schema.TypeRef{{Name: "String"}}}, "KeyboardButton.style"},
		{schema.Field{Name: "style", Types: []schema.TypeRef{{Name: "Integer"}}}, "requires a scalar String"},
		{schema.Field{Name: "style", Types: []schema.TypeRef{{Name: "String", Array: 1}}}, "requires a scalar String"},
	} {
		definitions := []schema.Definition{{Kind: "type", Name: "KeyboardButton", Fields: []schema.Field{tt.field}}}
		err := checkFieldOverrides(definitions, rules)
		if tt.want == "" && err != nil || tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)) {
			t.Errorf("field %+v: got %v, want %q", tt.field, err, tt.want)
		}
	}
}

func TestFieldOverridesKeepPackageAndOptionality(t *testing.T) {
	for _, tt := range []struct {
		owner, prefix, field, want string
		optional                   bool
	}{
		{"sendMessage", "models.", "parse_mode", "*models.ParseMode", true},
		{"sendChatAction", "models.", "action", "models.ChatAction", false},
		{"KeyboardButton", "", "style", "*ButtonStyle", true},
		{"RichMessageButton", "", "style", "*string", true},
	} {
		types := goTypes{model: tt.owner, prefix: tt.prefix}
		field := schema.Field{Name: tt.field, Optional: tt.optional, Types: []schema.TypeRef{{Name: "String"}}}
		if got, err := types.fieldType(field); err != nil || got != tt.want {
			t.Errorf("%s.%s: got %q (%v), want %q", tt.owner, tt.field, got, err, tt.want)
		}
	}
}
