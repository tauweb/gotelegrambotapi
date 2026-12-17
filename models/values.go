package models

import (
	"bytes"
	"encoding/json"
	"errors"
)

// Ptr preserves an explicit zero value in an optional API field.
func Ptr[T any](value T) *T { return &value }

// ChatID is a numeric Telegram chat ID or a public chat username.
type ChatID struct {
	numeric  int64
	username string
}

// NumericChatID constructs a numeric chat identifier.
func NumericChatID(id int64) ChatID { return ChatID{numeric: id} }

// NumericChatIDPtr constructs a numeric chat identifier for an optional field.
func NumericChatIDPtr(id int64) *ChatID { return Ptr(NumericChatID(id)) }

// UsernameChatID constructs a public chat identifier such as "@channel".
func UsernameChatID(username string) ChatID { return ChatID{username: username} }

func (id ChatID) MarshalJSON() ([]byte, error) {
	if id.username != "" {
		return json.Marshal(id.username)
	}
	return json.Marshal(id.numeric)
}

func (id *ChatID) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) == 0 || bytes.Equal(data, []byte("null")) {
		return errors.New("telegrambotapi: empty chat ID")
	}
	if data[0] == '"' {
		var username string
		if err := json.Unmarshal(data, &username); err != nil {
			return err
		}
		if username == "" {
			return errors.New("telegrambotapi: empty chat username")
		}
		*id = UsernameChatID(username)
		return nil
	}
	var numeric int64
	if err := json.Unmarshal(data, &numeric); err != nil {
		return err
	}
	*id = NumericChatID(numeric)
	return nil
}

// MessageOrTrue is returned by methods that edit either a chat or inline message.
// Exactly one field is set after decoding a successful response.
type MessageOrTrue struct {
	Message *Message
	True    bool
}

func (v *MessageOrTrue) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if bytes.Equal(data, []byte("true")) {
		*v = MessageOrTrue{True: true}
		return nil
	}
	if len(data) == 0 || data[0] != '{' {
		return errors.New("telegrambotapi: expected Message object or true")
	}
	var message Message
	if err := json.Unmarshal(data, &message); err != nil {
		return err
	}
	*v = MessageOrTrue{Message: &message}
	return nil
}
