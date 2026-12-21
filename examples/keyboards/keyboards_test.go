package main

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	tg "github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/botmock"
	"github.com/tauweb/gotelegrambotapi/keyboard"
	"github.com/tauweb/gotelegrambotapi/models"
)

func demo(t *testing.T) *botmock.Bot {
	m := botmock.NewBot(t)
	m.Chat.Type = models.ChatTypePrivate
	m.Bind(configure(m.Client).Handler())
	return m
}

func TestInlineAndReply(t *testing.T) {
	m := demo(t)
	m.SendCommand("/inline")
	m.ExpectKeyboard(keyboard.Inline(keyboard.Row(keyboard.Callback("Say hello", "hello"), keyboard.Callback("Close", "close"))))
	m.Click("hello")
	m.ExpectAnswer("Hello!", false)
	m.SendCommand("/reply")
	m.ExpectText("Reply buttons")
	m.SendText("Colors")
	m.ExpectText("Button styles")
	m.SendText("Hide")
	m.ExpectText("Reply keyboard removed")
	m.SendCommand("/remove")
	m.ExpectText("Reply keyboard removed")
	m.SendCommand("/special")
	m.ExpectText("Sharing is optional. Use Hide to dismiss.")
}

func TestActions(t *testing.T) {
	m := demo(t)
	m.SendCommand("builder")
	m.Click("code")
	m.ExpectAnswer("DEMO-42", true)
	m.SendCommand("dynamic")
	m.Click("pick:101")
	m.ExpectAnswer("Selected Tea", false)
	m.SendCommand("grid")
	m.Click("pick:112")
	m.ExpectAnswer("Selected Water", false)
	m.SendCommand("styles")
	m.Click("color:danger")
	m.ExpectAnswer("danger", false)
	m.SendCommand("callbacks")
	m.Click("quantity:101:2")
	m.ExpectAnswer("Tea × 2", true)
	tag, err := keyboard.Action("Show tag", "tag").DataEncoded("drink:tea").WithData()
	if err != nil {
		t.Fatal(err)
	}
	m.Click(*tag.CallbackData)
	m.ExpectAnswer("drink:tea", false)
	for _, bad := range []string{"pick:99", "quantity:101:0", "tag:invalid", "page:0", "page:999", "page:1:2", "nav:unknown", "stale"} {
		m.Click(bad)
		m.ExpectAnswer("This button is no longer available. Try /start.", true)
	}
}

func TestNavigation(t *testing.T) {
	m := demo(t)
	m.SendCommand("pagination")
	m.ExpectText("Catalog 1/3")
	m.Click("page:3")
	m.ExpectText("Catalog 3/3")
	m.ExpectAnswer("", false)
	m.Click("pick:112")
	m.ExpectAnswer("Selected Water", false)
	m.SendCommand("navigation")
	m.ExpectText("Main menu")
	for _, step := range []struct{ data, title string }{{"nav:settings", "Settings"}, {"nav:about", "Keyboard demo"}, {"nav:settings", "Settings"}, {"nav:home", "Main menu"}} {
		m.Click(step.data)
		m.ExpectText(step.title)
		m.ExpectAnswer("", false)
	}
}

// Inspect the wire request because removing markup sends no new message.
func TestClose(t *testing.T) {
	var edited, acked bool
	client, err := botmock.New(func(method string, r *http.Request) (int, string) {
		switch method {
		case "editMessageReplyMarkup":
			var p tg.EditMessageReplyMarkupParams
			if err := json.NewDecoder(r.Body).Decode(&p); err != nil || p.ReplyMarkup != nil || p.MessageID == nil || *p.MessageID != 42 {
				t.Fatal(p, err)
			}
			edited = true
		case "answerCallbackQuery":
			acked = true
		default:
			t.Fatal(method)
		}
		return 200, `{"ok":true,"result":true}`
	})
	if err != nil {
		t.Fatal(err)
	}
	h, err := configure(client).Handler()
	if err != nil {
		t.Fatal(err)
	}
	msg := &models.Message{MessageID: 42, Chat: &models.Chat{ID: 1, Type: models.ChatTypePrivate}}
	q := &models.CallbackQuery{ID: "q", Data: models.Ptr("close"), Message: models.Ptr(models.NewMaybeInaccessibleMessage(msg))}
	if err = h(context.Background(), &models.Update{CallbackQuery: q}); err != nil || !edited || !acked {
		t.Fatal(err, edited, acked)
	}
}

func TestSpecialRequests(t *testing.T) {
	var received []string
	client, err := botmock.New(func(method string, r *http.Request) (int, string) {
		var p tg.SendMessageParams
		if method != "sendMessage" || json.NewDecoder(r.Body).Decode(&p) != nil {
			t.Fatal(method)
		}
		received = append(received, p.Text)
		return 200, `{"ok":true,"result":{"message_id":12}}`
	})
	if err != nil {
		t.Fatal(err)
	}
	h, err := configure(client).Handler()
	if err != nil {
		t.Fatal(err)
	}
	for i, m := range []*models.Message{{Contact: &models.Contact{}}, {Location: &models.Location{}}} {
		m.Chat = &models.Chat{ID: 1, Type: models.ChatTypePrivate}
		m.MessageID = int64(i + 1)
		if err := h(context.Background(), &models.Update{Message: m}); err != nil {
			t.Fatal(err)
		}
	}
	if len(received) != 2 || received[0] != "Contact received" || received[1] != "Location received" {
		t.Fatal(received)
	}
}
