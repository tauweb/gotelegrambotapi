package models_test

import (
	"encoding/json"
	"testing"

	"github.com/tauweb/gotelegrambotapi/models"
)

func TestMaybeInaccessibleMessageIDs(t *testing.T) {
	for _, tt := range []struct {
		name, payload string
		ok            bool
	}{
		{"accessible", `{"chat":{"id":-1001},"message_id":42,"date":123}`, true},
		{"inaccessible", `{"chat":{"id":-1001},"message_id":42,"date":0}`, true},
		{"missing chat", `{"message_id":42,"date":123}`, false},
		{"missing chat ID", `{"chat":{},"message_id":42,"date":123}`, false},
		{"zero message ID", `{"chat":{"id":-1001},"message_id":0,"date":0}`, false},
		{"unknown variant", `{"future_field":true}`, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var message models.MaybeInaccessibleMessage
			if err := json.Unmarshal([]byte(tt.payload), &message); err != nil {
				t.Fatal(err)
			}
			chatID, messageID, ok := message.MessageIDs()
			if ok != tt.ok || ok && (chatID != -1001 || messageID != 42) ||
				!ok && (chatID != 0 || messageID != 0) {
				t.Fatalf("got (%d, %d, %t), want valid IDs: %t", chatID, messageID, ok, tt.ok)
			}
		})
	}

	var absent *models.MaybeInaccessibleMessage
	if _, _, ok := absent.MessageIDs(); ok {
		t.Fatal("an absent callback message has no IDs")
	}
}
