package models

import (
	"encoding/json"
	"testing"
)

func TestButtonStyle(t *testing.T) {
	for _, tt := range []struct {
		button any
		want   string
	}{
		{InlineKeyboardButton{Text: "OK", Style: Ptr(ButtonStyleSuccess)}, `{"text":"OK","style":"success"}`},
		{KeyboardButton{Text: "Back", Style: Ptr(ButtonStylePrimary)}, `{"text":"Back","style":"primary"}`},
		{InlineKeyboardButton{Text: "Delete", Style: Ptr(ButtonStyleDanger)}, `{"text":"Delete","style":"danger"}`},
		{KeyboardButton{Text: "Default"}, `{"text":"Default"}`},
	} {
		got, err := json.Marshal(tt.button)
		if err != nil || string(got) != tt.want {
			t.Errorf("got %s (%v), want %s", got, err, tt.want)
		}
	}
	if _, err := json.Marshal(KeyboardButton{Style: Ptr(ButtonStyle("purple"))}); err == nil {
		t.Fatal("expected an unsupported style to be rejected")
	}
}
