package generate

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"

	"github.com/tauweb/gotelegrambotapi/internal/schema"
)

// Check every generated method against the pinned schema, including the
// distinction between optional and required chat identifiers.
func TestMethodOptionality(t *testing.T) {
	data, err := os.ReadFile("../../schema-10.5.json")
	if err != nil {
		t.Fatal(err)
	}
	var snapshot struct{ Definitions []schema.Definition }
	if err = json.Unmarshal(data, &snapshot); err != nil {
		t.Fatal(err)
	}
	file, err := parser.ParseFile(token.NewFileSet(), "../../methods_gen.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, d := range snapshot.Definitions {
		if d.Kind != "method" || len(d.Fields) == 0 {
			continue
		}
		name := strings.ToUpper(d.Name[:1]) + d.Name[1:] + "Params"
		obj := file.Scope.Lookup(name)
		if obj == nil {
			t.Fatal(name)
		}
		fields := obj.Decl.(*ast.TypeSpec).Type.(*ast.StructType).Fields.List
		if len(fields) != len(d.Fields) {
			t.Fatal(name)
		}
		for i, f := range d.Fields {
			field := fields[i]
			_, ptr := field.Type.(*ast.StarExpr)
			if field.Names[0].Name != exported(f.Name) || f.Optional && !ptr || f.Name == "chat_id" && ptr != f.Optional || strings.Contains(field.Tag.Value, ",omitempty") != canOmit(f) {
				t.Errorf("%s.%s: optional=%v pointer=%v tag=%s", name, f.Name, f.Optional, ptr, field.Tag.Value)
			}
			checked++
		}
	}
	if checked == 0 {
		t.Fatal("no fields checked")
	}
	t.Logf("checked %d method fields", checked)
}
