package models

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

func splitVariant(data []byte, tag string) (map[string]json.RawMessage, string, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, "", err
	}
	if fields == nil {
		return nil, "", errors.New("telegrambotapi: expected a variant object, got null")
	}
	var kind string
	if raw, ok := fields[tag]; tag != "" && ok {
		if err := json.Unmarshal(raw, &kind); err != nil {
			return nil, "", fmt.Errorf("telegrambotapi: invalid variant discriminator %q: %w", tag, err)
		}
	}
	return fields, kind, nil
}

func chooseVariant(fields map[string]json.RawMessage, keys ...string) int {
	selected := -1
	for index, key := range keys {
		if value, found := fields[key]; found && !bytes.Equal(value, []byte("null")) {
			if selected >= 0 {
				return -1
			}
			selected = index
		}
	}
	return selected
}

func marshalTaggedVariant(tag, expected string, value any) ([]byte, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	if expected == "" {
		if bytes.Equal(data, []byte("null")) {
			return nil, errors.New("telegrambotapi: variant is nil")
		}
		return data, nil
	}
	fields, actual, err := splitVariant(data, tag)
	if err != nil {
		return nil, err
	}
	if actual != "" && actual != expected {
		return nil, fmt.Errorf("telegrambotapi: variant type %q conflicts with %q", actual, expected)
	}
	fields[tag], err = json.Marshal(expected)
	if err != nil {
		return nil, err
	}
	return json.Marshal(fields)
}

func variantShape(data []byte) byte {
	data = bytes.TrimSpace(data)
	if len(data) == 0 {
		return 0
	}
	return data[0]
}

func messageDateShape(date json.RawMessage) int {
	var timestamp int64
	if shape := variantShape(date); shape < '0' || shape > '9' {
		return -1
	}
	if err := json.Unmarshal(date, &timestamp); err != nil {
		return -1
	}
	if timestamp == 0 {
		return 0
	}
	return 1
}

// A venue satisfies the location shape, too. Prefer only a strict superset
// of all other matches; unrelated shapes must not silently win by field count.
func chooseShape(fields map[string]json.RawMessage, cases ...[]string) int {
	var matches []int
	for i, keys := range cases {
		matchesShape := true
		for _, key := range keys {
			if len(fields[key]) == 0 || bytes.Equal(fields[key], []byte("null")) {
				matchesShape = false
				break
			}
		}
		if matchesShape {
			matches = append(matches, i)
		}
	}
	for _, candidate := range matches {
		best := true
		for _, alternative := range matches {
			if alternative == candidate {
				continue
			}
			contains := len(cases[candidate]) > len(cases[alternative])
			for _, key := range cases[alternative] {
				contains = contains && slices.Contains(cases[candidate], key)
			}
			best = best && contains
		}
		if best {
			return candidate
		}
	}
	return -1
}

func cloneVariant(data []byte) json.RawMessage { return json.RawMessage(bytes.Clone(data)) }

func marshalUnknownVariant(data json.RawMessage) ([]byte, error) {
	if len(data) == 0 {
		return nil, errors.New("telegrambotapi: variant is not set")
	}
	return data, nil
}
