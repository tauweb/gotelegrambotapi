package bot

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/tauweb/gotelegrambotapi/botmock"
	"github.com/tauweb/gotelegrambotapi/models"
)

func TestContextSendCallbackTopic(t *testing.T) {
	var method string
	var body map[string]any
	client, err := botmock.New(func(name string, r *http.Request) (int, string) {
		method, body = name, nil
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["chat_id"] != float64(7) || body["message_thread_id"] != float64(8) || body["business_connection_id"] != "biz" {
			t.Fatal(body)
		}
		if name == "sendChatAction" {
			return 200, `{"ok":true,"result":true}`
		}
		return 200, `{"ok":true,"result":{"message_id":1}}`
	})
	if err != nil {
		t.Fatal(err)
	}
	msg := &models.Message{Chat: &models.Chat{ID: 7}, MessageThreadID: models.Ptr(int64(8)), BusinessConnectionID: models.Ptr("biz")}
	c := &Context{context.Background(), client, &models.Update{CallbackQuery: &models.CallbackQuery{Message: models.Ptr(models.NewMaybeInaccessibleMessage(msg))}}}
	if err := c.Typing(); err != nil || body["action"] != "typing" {
		t.Fatal(err, body)
	}
	if err := c.SendText("hi"); err != nil || body["text"] != "hi" {
		t.Fatal(err, body)
	}
	b := Message("👍").Code("a").Underline("b").Strikethrough("c").Spoiler("d")
	if err := c.SendPhoto("id", b); err != nil || method != "sendPhoto" || body["photo"] != "id" || body["caption"] != "👍abcd" {
		t.Fatal(err, body)
	}
	entities := body["caption_entities"].([]any)
	for i, kind := range []string{"code", "underline", "strikethrough", "spoiler"} {
		e := entities[i].(map[string]any)
		if e["type"] != kind || e["offset"] != float64(i+2) {
			t.Fatal(e)
		}
	}
	if err := c.SendVideo("vid", nil); err != nil || method != "sendVideo" || body["video"] != "vid" || body["caption"] != nil {
		t.Fatal(err, body)
	}
	if err := c.SendDocument("doc", nil); err != nil || method != "sendDocument" || body["document"] != "doc" {
		t.Fatal(err, body)
	}
	if c.SendPhoto("", nil) == nil {
		t.Fatal("accepted empty reference")
	}
}

func TestMessageDeliveryOptions(t *testing.T) {
	b := Message("👍").NewLine().Bold("ok")
	p := b.Build(models.NumericChatID(7))
	if p.Text != "👍\nok" || (*p.Entities)[0].Offset != 3 || p.DisableNotification != nil || p.ProtectContent != nil || p.LinkPreviewOptions != nil || p.ReplyParameters != nil {
		t.Fatal(p)
	}
	b.Silent().Protect().NoPreview().ReplyTo(42)
	client, err := botmock.New(func(method string, r *http.Request) (int, string) {
		var data map[string]any
		if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
			t.Fatal(err)
		}
		reply, _ := data["reply_parameters"].(map[string]any)
		if data["disable_notification"] != true || data["protect_content"] != true || reply["message_id"] != float64(42) {
			t.Fatal(method, data)
		}
		preview, ok := data["link_preview_options"].(map[string]any)
		if method == "sendMessage" {
			if preview["is_disabled"] != true {
				t.Fatal(data)
			}
		} else if ok {
			t.Fatal(method, data)
		}
		return 200, `{"ok":true,"result":{"message_id":1}}`
	})
	if err != nil {
		t.Fatal(err)
	}
	c := &Context{context.Background(), client, &models.Update{Message: &models.Message{Chat: &models.Chat{ID: 7}}}}
	for _, err := range []error{c.Send(b), c.SendPhoto("id", b), c.SendVideo("id", b), c.SendDocument("id", b)} {
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestKeepTypingStops(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	calls := 0
	client, err := botmock.New(func(name string, r *http.Request) (int, string) {
		calls++
		if calls == 2 {
			cancel()
		}
		return 200, `{"ok":true,"result":true}`
	})
	if err != nil {
		t.Fatal(err)
	}
	c := &Context{ctx, client, &models.Update{Message: &models.Message{Chat: &models.Chat{ID: 7}}}}
	if err := c.keepTyping(ctx, time.Millisecond); !errors.Is(err, context.Canceled) || calls != 2 {
		t.Fatal(err, calls)
	}
}
