package bot

import (
	"context"
	"encoding/json"
	"github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/botmock"
	"github.com/tauweb/gotelegrambotapi/models"
	"net/http"
	"testing"
)

func TestContextFormatting(t *testing.T) {
	var got gotelegrambotapi.SendMessageParams
	client, err := botmock.New(func(_ string, r *http.Request) (int, string) {
		got = gotelegrambotapi.SendMessageParams{}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatal(err)
		}
		return 200, `{"ok":true,"result":{"message_id":2}}`
	})
	if err != nil {
		t.Fatal(err)
	}
	c := &Context{Context: context.Background(), Client: client, Update: &models.Update{Message: &models.Message{Chat: &models.Chat{ID: 1}, MessageID: 7, MessageThreadID: models.Ptr(int64(11))}}}
	for i, send := range []func(string) error{c.SendHTML, c.SendMarkdownV2, c.ReplyHTML, c.ReplyMarkdownV2} {
		if err := send("ok"); err != nil {
			t.Fatal(err)
		}
		mode := models.ParseModeHTML
		if i%2 == 1 {
			mode = models.ParseModeMarkdownV2
		}
		if got.ParseMode == nil || *got.ParseMode != mode || got.MessageThreadID == nil || *got.MessageThreadID != 11 || (got.ReplyParameters != nil) != (i >= 2) {
			t.Fatal(got)
		}
	}
}
