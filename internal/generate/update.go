package generate

import (
	"fmt"
	"strings"

	"github.com/tauweb/gotelegrambotapi/internal/schema"
)

func renderUpdateCodec(out *strings.Builder, fields []schema.Field) {
	fmt.Fprint(out, `
func (u *Update) UnmarshalJSON(data []byte) error {
	if decodeCommonUpdate(data, u) { return nil }
	fields, err := updateObject(data)
	if err != nil { return err }
	var decoded Update
	for name, value := range fields {
		switch name {
`)
	for _, field := range fields {
		fmt.Fprintf(out, "case %q: err = json.Unmarshal(value, &decoded.%s)\n", field.Name, exported(field.Name))
	}
	fmt.Fprint(out, `
		default:
			if decoded.unknownFields == nil { decoded.unknownFields = make(map[string]json.RawMessage) }
			decoded.unknownFields[name] = value
		}
		if err != nil { return invalidUpdateField(name, err) }
	}
	*u = decoded
	return nil
}
`)
}
