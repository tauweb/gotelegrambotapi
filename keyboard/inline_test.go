package keyboard_test

import (
	"encoding/json"
	"testing"

	api "github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/keyboard"
	"github.com/tauweb/gotelegrambotapi/models"
)

func TestInlineSendMessage(t *testing.T) {
	grid := keyboard.Inline(
		keyboard.Row(keyboard.Callback("Next", "page:2"), keyboard.URL("Docs", "https://example.com")),
		keyboard.Row(),
	)
	markup := models.NewReplyMarkup(grid)
	got, err := json.Marshal(api.SendMessageParams{Text: "Menu", ReplyMarkup: &markup})
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"text":"Menu","reply_markup":{"inline_keyboard":[[{"text":"Next","callback_data":"page:2"},{"text":"Docs","url":"https://example.com"}]]}}`
	if string(got) != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestEmptyInlineGrid(t *testing.T) {
	got, err := json.Marshal(keyboard.Inline())
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `{"inline_keyboard":[]}` {
		t.Fatalf("unexpected empty keyboard: %s", got)
	}
}
