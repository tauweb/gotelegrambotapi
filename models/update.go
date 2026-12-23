package models

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
)

type updateJSON Update

// UnknownFields returns a copy of the top-level update fields not recognized
// by this version of the library, for forwarding or custom decoding.
func (u Update) UnknownFields() map[string]json.RawMessage {
	if len(u.unknownFields) == 0 {
		return nil
	}
	fields := make(map[string]json.RawMessage, len(u.unknownFields))
	for key, value := range u.unknownFields {
		fields[key] = cloneVariant(value)
	}
	return fields
}

func (u Update) MarshalJSON() ([]byte, error) {
	data, err := json.Marshal(updateJSON(u))
	if err != nil || len(u.unknownFields) == 0 {
		return data, err
	}
	fields, err := updateObject(data)
	if err != nil {
		return nil, err
	}
	for key, value := range u.unknownFields {
		if _, exists := fields[key]; !exists {
			fields[key] = value
		}
	}
	return json.Marshal(fields)
}

func updateObject(data []byte) (map[string]json.RawMessage, error) {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil {
		return nil, err
	}
	if object == nil {
		return nil, errors.New("telegrambotapi: expected an update object")
	}
	return object, nil
}

func invalidUpdateField(name string, err error) error {
	return fmt.Errorf("telegrambotapi: invalid update field %q: %w", name, err)
}

// decodeCommonUpdate handles the two most frequent wire envelopes. Decode
// the entire remaining value so a second top-level field always falls back
// to the generated decoder (including unknown and duplicate keys).
func decodeCommonUpdate(data []byte, dst *Update) bool {
	rest, ok := bytes.CutPrefix(data, []byte(`{"update_id":`))
	if !ok || len(rest) == 0 || rest[len(rest)-1] != '}' {
		return false
	}
	id, tail, ok := bytes.Cut(rest[:len(rest)-1], []byte(","))
	id = bytes.Trim(id, " \r\n\t")
	if !ok || len(id) == 0 || id[0] < '0' || id[0] > '9' || (id[0] == '0' && len(id) > 1) {
		return false
	}
	n, err := strconv.ParseUint(string(id), 10, 63)
	if err != nil {
		return false
	}
	tail = bytes.TrimLeft(tail, " \r\n\t")
	decoded := Update{UpdateID: int64(n)}
	switch {
	case bytes.HasPrefix(tail, []byte(`"message":`)):
		var value *Message
		err = json.Unmarshal(tail[len(`"message":`):], &value)
		decoded.Message = value
	case bytes.HasPrefix(tail, []byte(`"callback_query":`)):
		var value *CallbackQuery
		err = json.Unmarshal(tail[len(`"callback_query":`):], &value)
		decoded.CallbackQuery = value
	default:
		return false
	}
	if err != nil {
		return false
	}
	*dst = decoded
	return true
}
