package models

import (
	"encoding/json"
	"errors"
	"fmt"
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
