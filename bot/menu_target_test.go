package bot

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/tauweb/gotelegrambotapi/botmock"
	"github.com/tauweb/gotelegrambotapi/models"
)

func TestExplicitMenu(t *testing.T) {
	var calls int
	client, err := botmock.New(func(method string, r *http.Request) (int, string) {
		calls++
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["chat_id"] != float64(-17) {
			t.Fatal(body)
		}
		if calls == 1 {
			if method != "sendMessage" || body["reply_parameters"].(map[string]any)["message_id"] != float64(42) {
				t.Fatal(method, body)
			}
			return 200, `{"ok":true,"result":{"message_id":50}}`
		}
		if method != "editMessageText" || body["message_id"] != float64(42) || body["reply_parameters"] != nil {
			t.Fatal(method, body)
		}
		return 400, `{"ok":false,"error_code":400,"description":"failed edit"}`
	})
	if err != nil {
		t.Fatal(err)
	}
	target := MenuTarget{ChatID: -17, MessageID: 42}
	b := Message("menu").ReplyTo(7)
	if err := target.Send(context.Background(), client, b); err != nil {
		t.Fatal(err)
	}
	target.Edit = true
	if err := target.Send(context.Background(), client, b); err == nil || calls != 2 {
		t.Fatal(err, calls)
	}
	if *b.Build(models.NumericChatID(-17)).ReplyParameters.MessageID != 7 {
		t.Fatal("changed original builder")
	}
}
