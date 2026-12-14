package keyboard_test

import (
	"encoding/json"
	"testing"

	"github.com/tauweb/gotelegrambotapi/keyboard"
	"github.com/tauweb/gotelegrambotapi/models"
)

func TestReplyMarkup(t *testing.T) {
	grid := keyboard.Reply(keyboard.ReplyRow(), keyboard.ReplyRow(keyboard.Text("Help")))
	resize := true
	grid.ResizeKeyboard = &resize
	for _, tt := range []struct {
		value models.ReplyMarkupVariant
		want  string
	}{
		{grid, `{"keyboard":[[{"text":"Help"}]],"resize_keyboard":true}`},
		{keyboard.RemoveReply(), `{"remove_keyboard":true}`},
	} {
		got, err := json.Marshal(models.NewReplyMarkup(tt.value))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != tt.want {
			t.Errorf("got %s, want %s", got, tt.want)
		}
	}
}
