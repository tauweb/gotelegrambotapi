package keyboard

import (
	"encoding/json"
	"testing"

	"github.com/tauweb/gotelegrambotapi/models"
)

func TestFluent(t *testing.T) {
	b := NewInline().Row().Callback("Go", "go").URL("Site", "https://example.org")
	first := b.Build()
	grid := b.Row().Row().Callback("Next", "next").Build().InlineKeyboard
	if len(first.InlineKeyboard) != 1 || len(grid) != 2 || len(grid[0]) != 2 || *grid[1][0].CallbackData != "next" {
		t.Fatal(grid)
	}
	r := NewReply().Text("Yes").Text("No").Row().Text("Back").Resize().OneTime().Build()
	if len(r.Keyboard) != 2 || !*r.ResizeKeyboard || !*r.OneTimeKeyboard {
		t.Fatal(r)
	}
}

func TestPrivateChatButtons(t *testing.T) {
	const url = "https://example.com/app?report_id=42"
	inline := NewInline().WebApp("Открыть", url).Row().Callback("Back", "back").Build()
	reply := NewReply().RequestContact("Share phone").Text("Skip").Resize().OneTime().Build()
	for _, tc := range []struct {
		name   string
		markup models.ReplyMarkup
		want   string
	}{
		{"web app", models.NewReplyMarkup(inline), `{"inline_keyboard":[[{"text":"Открыть","web_app":{"url":"https://example.com/app?report_id=42"}}],[{"text":"Back","callback_data":"back"}]]}`},
		{"contact", models.NewReplyMarkup(reply), `{"keyboard":[[{"text":"Share phone","request_contact":true},{"text":"Skip"}]],"resize_keyboard":true,"one_time_keyboard":true}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			payload, err := json.Marshal(tc.markup)
			if err != nil {
				t.Fatal(err)
			}
			if string(payload) != tc.want {
				t.Fatalf("got %s, want %s", payload, tc.want)
			}
		})
	}
}
