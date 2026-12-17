package generate

import (
	"strings"
	"testing"

	"github.com/tauweb/gotelegrambotapi/internal/schema"
)

func TestUnsupportedVariantRefs(t *testing.T) {
	a := schema.Definition{Name: "A", Fields: []schema.Field{{Name: "type", Literal: "a"}}}
	for _, ref := range []schema.TypeRef{{Name: "A"}, {Name: "A", Array: 1}, {Name: "A", Variants: []schema.TypeRef{{Name: "B"}}}} {
		u := schema.Definition{Name: "Example", Variants: []schema.TypeRef{{Name: "A"}, ref}}
		if err := renderDiscriminatedUnion(new(strings.Builder), u, map[string]schema.Definition{"A": a}, "type"); err == nil {
			t.Fatal(ref)
		}
	}
}
