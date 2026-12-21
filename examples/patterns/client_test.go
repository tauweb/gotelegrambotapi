package patterns_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	tg "github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/bot"
	"github.com/tauweb/gotelegrambotapi/botmock"
	"github.com/tauweb/gotelegrambotapi/format"
	"github.com/tauweb/gotelegrambotapi/models"
)

func TestRawUpdatesAndFormatting(t *testing.T) {
	var events []tg.RequestEvent
	transport := botmock.Respond(func(method string, r *http.Request) (int, string) {
		if method == "getUpdates" {
			return 200, `{"ok":true,"result":[{"update_id":11,"future_event":{"version":1}}]}`
		}
		var p tg.SendMessageParams
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			t.Fatal(err)
		}
		if p.Text == "<b>A &amp; B</b>" {
			if p.ParseMode == nil || *p.ParseMode != models.ParseModeHTML {
				t.Fatal("missing HTML mode")
			}
		} else if p.Text != "A & B" || p.ParseMode != nil {
			t.Fatal(p)
		}
		return 200, `{"ok":true,"result":{"message_id":1}}`
	})
	client, err := tg.New(tg.Config{Token: "1:mock", HTTPClient: &http.Client{Transport: transport},
		HTTPTimeout: 30 * time.Second, PollTimeout: 10 * time.Second, ParseMode: models.ParseModeHTML,
		// This example is sequential. Synchronize shared metrics when using workers.
		AfterRequest: func(e tg.RequestEvent) { events = append(events, e) },
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	raw, err := client.GetUpdatesRaw(ctx, nil)
	if err != nil || len(raw) != 1 {
		t.Fatal(err)
	}
	var u models.Update
	if err = json.Unmarshal(raw[0], &u); err != nil {
		t.Fatal(err)
	}
	if _, ok := u.UnknownFields()["future_event"]; !ok {
		t.Fatal("missing extension")
	}
	chat := models.NumericChatID(42)
	name := "A & B"
	if _, err := client.SendText(ctx, chat, "<b>"+format.HTML(name)+"</b>"); err != nil {
		t.Fatal(err)
	}
	if _, err := client.WithoutParseMode().SendText(ctx, chat, name); err != nil {
		t.Fatal(err)
	}
	if len(events) != 3 {
		t.Fatal(events)
	}
}

// Use the message attached to a callback as the target. All calls stay in memory.
func TestMessageActions(t *testing.T) {
	var calls []string
	client, err := botmock.New(func(method string, r *http.Request) (int, string) {
		calls = append(calls, method)
		switch method {
		case "copyMessage", "forwardMessage":
			return 200, `{"ok":true,"result":{"message_id":12}}`
		case "sendDocument":
			if err := r.ParseMultipartForm(4096); err != nil {
				t.Fatal(err)
			}
			defer r.MultipartForm.RemoveAll()
			if r.FormValue("message_thread_id") != "5" || len(r.MultipartForm.File["upload"]) != 1 {
				t.Fatal("missing topic or upload")
			}
			return 200, `{"ok":true,"result":{"message_id":13}}`
		}
		return 200, `{"ok":true,"result":true}`
	})
	if err != nil {
		t.Fatal(err)
	}
	post := &models.Message{Chat: &models.Chat{ID: 8}, MessageID: 10, MessageThreadID: models.Ptr(int64(5))}
	c := &bot.Context{Context: context.Background(), Client: client, Update: &models.Update{CallbackQuery: &models.CallbackQuery{
		ID: "edit", Message: models.Ptr(models.NewMaybeInaccessibleMessage(post)),
	}}}
	// Acknowledge before slow work. Restrict moderation handlers to authorized senders.
	archive := models.NumericChatID(9)
	for _, operation := range []func() error{
		c.Ack, c.Typing,
		func() error { return c.EditCaption("Updated caption") },
		c.RemoveInlineKeyboard,
		func() error { return c.CopyTo(archive) },
		func() error { return c.ForwardTo(archive) },
		func() error { return c.SendDocumentReader(strings.NewReader("summary"), "report.txt") },
		c.Pin, c.Unpin, c.Delete,
	} {
		if err := operation(); err != nil {
			t.Fatal(err)
		}
	}
	want := "answerCallbackQuery,sendChatAction,editMessageCaption,editMessageReplyMarkup,copyMessage,forwardMessage,sendDocument,pinChatMessage,unpinChatMessage,deleteMessage"
	if strings.Join(calls, ",") != want {
		t.Fatal(calls)
	}
}
