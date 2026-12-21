package botmock

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strings"

	api "github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/updates"
)

type TestingT interface {
	Helper()
	Fatalf(string, ...any)
}

// Bot drives a sequential test scenario. Configure routes before Bind.
type Bot struct {
	Client *api.Client
	User   models.User
	Chat   models.Chat
	t      TestingT
	handle updates.Handler
	seq    int64
	target int64
	last   *models.Message
	sent   *api.SendMessageParams
	ack    *api.AnswerCallbackQueryParams
}

func NewBot(t TestingT) *Bot {
	t.Helper()
	b := &Bot{t: t, User: models.User{ID: 1, FirstName: "Test"}, Chat: models.Chat{ID: 1}}
	client, err := New(b.respond)
	if err != nil {
		t.Fatalf("botmock: %v", err)
	}
	b.Client = client
	return b
}
func (b *Bot) Bind(h updates.Handler, err error) {
	b.t.Helper()
	if err != nil || h == nil {
		b.t.Fatalf("botmock: invalid handler: %v", err)
	}
	b.handle = h
}
func (b *Bot) respond(method string, r *http.Request) (int, string) {
	dec := json.NewDecoder(r.Body)
	switch method {
	case "sendMessage", "editMessageText":
		var p api.SendMessageParams
		if err := dec.Decode(&p); err != nil {
			b.t.Fatalf("botmock: %v", err)
		}
		b.sent = &p
		id := 1000 + b.seq
		if method == "editMessageText" && b.last != nil {
			id = b.last.MessageID
		}
		b.last = &models.Message{MessageID: id, Chat: &b.Chat, Text: &p.Text}
		if p.ReplyMarkup != nil {
			b.last.ReplyMarkup, _ = p.ReplyMarkup.Variant().(*models.InlineKeyboardMarkup)
		}
		return 200, fmt.Sprintf(`{"ok":true,"result":{"message_id":%d}}`, id)
	case "answerCallbackQuery":
		var q api.AnswerCallbackQueryParams
		if err := dec.Decode(&q); err != nil {
			b.t.Fatalf("botmock: %v", err)
		}
		b.ack = &q
		return 200, `{"ok":true,"result":true}`
	default:
		b.t.Fatalf("botmock: unsupported method %s, use botmock.New for custom responses", method)
		return 400, `{"ok":false}`
	}
}
func (b *Bot) deliver(u *models.Update) {
	b.t.Helper()
	if b.handle == nil {
		b.t.Fatalf("botmock: call Bind first")
	}
	b.target = 0
	if u.Message != nil {
		b.target = u.Message.MessageID
	} else if u.CallbackQuery != nil && b.last != nil {
		b.target = b.last.MessageID
	}
	b.sent = nil
	b.ack = nil
	b.seq++
	u.UpdateID = b.seq
	if err := b.handle(context.Background(), u); err != nil {
		b.t.Fatalf("botmock: %v", err)
	}
}
func (b *Bot) message(text string) *models.Message {
	user, chat := b.User, b.Chat
	return &models.Message{MessageID: b.seq + 1, Text: &text, Chat: &chat, From: &user}
}
func (b *Bot) SendCommand(text string) {
	b.t.Helper()
	if !strings.HasPrefix(text, "/") {
		text = "/" + text
	}
	m := b.message(text)
	m.Entities = &[]*models.MessageEntity{{Type: models.MessageEntityBotCommand, Length: int64(len(strings.Fields(text)[0]))}}
	b.deliver(&models.Update{Message: m})
}
func (b *Bot) SendText(text string) {
	b.t.Helper()
	b.deliver(&models.Update{Message: b.message(text)})
}
func (b *Bot) Click(data string) {
	b.t.Helper()
	if b.last == nil {
		b.t.Fatalf("botmock: no message to click")
	}
	user := b.User
	q := &models.CallbackQuery{ID: fmt.Sprint(b.seq + 1), From: &user, Data: &data, Message: models.Ptr(models.NewMaybeInaccessibleMessage(b.last))}
	b.deliver(&models.Update{CallbackQuery: q})
}
func (b *Bot) ExpectText(want string) {
	b.t.Helper()
	if b.sent == nil {
		b.t.Fatalf("botmock: expected text %q but nothing was sent", want)
	}
	if b.sent.Text != want {
		b.t.Fatalf("botmock: got %q, want %q", b.sent.Text, want)
	}
}
func (b *Bot) ExpectReply(want string) {
	b.t.Helper()
	b.ExpectText(want)
	if p := b.sent.ReplyParameters; p == nil || p.MessageID == nil || *p.MessageID != b.target {
		b.t.Fatalf("botmock: expected reply to message %d", b.target)
	}
}
func (b *Bot) ExpectKeyboard(want *models.InlineKeyboardMarkup) {
	b.t.Helper()
	if b.sent == nil || !reflect.DeepEqual(b.last.ReplyMarkup, want) {
		b.t.Fatalf("botmock: inline keyboard mismatch, expected %+v", want)
	}
}
func (b *Bot) ExpectAnswer(text string, alert bool) {
	b.t.Helper()
	if b.ack == nil {
		b.t.Fatalf("botmock: expected callback answer")
	}
	var got string
	if b.ack.Text != nil {
		got = *b.ack.Text
	}
	if got != text || (b.ack.ShowAlert != nil && *b.ack.ShowAlert) != alert {
		b.t.Fatalf("botmock: unexpected answer %+v", b.ack)
	}
}
