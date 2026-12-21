package bot

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	api "github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/botmock"
	"github.com/tauweb/gotelegrambotapi/keyboard"
	"github.com/tauweb/gotelegrambotapi/models"
)

func TestAppRoutes(t *testing.T) {
	client, err := botmock.New(func(string, *http.Request) (int, string) { t.Fatal("unexpected network"); return 0, "" })
	if err != nil {
		t.Fatal(err)
	}
	app := New(client)
	var hit string
	mark := func(name string) Handler { return func(c *Context) error { hit = name; return nil } }
	app.OnUnhandled(mark("fallback"))
	app.OnUnknownCommand(mark("unknown"))
	app.OnText(mark("text"))
	app.OnPhoto(mark("photo"))
	app.OnDocument(mark("doc"))
	app.Command("start", func(c *Context) error {
		n, err := c.ArgInt64(0)
		if n != 42 || err != nil || len(c.Entities()) != 1 {
			t.Fatal(c.Args())
		}
		hit = "start"
		return nil
	})
	app.Username = "Demo"
	h, err := app.Handler()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		msg  models.Message
		want string
	}{
		{models.Message{Text: models.Ptr("/start@Demo 42")}, "start"},
		{models.Message{Text: models.Ptr("/else")}, "unknown"},
		{models.Message{Text: models.Ptr("/start@other")}, "fallback"},
		{models.Message{Text: models.Ptr("hi")}, "text"},
		{models.Message{Photo: models.Ptr([]*models.PhotoSize{{}})}, "photo"},
		{models.Message{Document: &models.Document{}}, "doc"},
		{models.Message{}, "fallback"},
	} {
		m := tc.msg
		if m.Text != nil && strings.HasPrefix(*m.Text, "/") {
			m.Entities = &[]*models.MessageEntity{{Type: models.MessageEntityBotCommand, Length: int64(len(strings.Fields(*m.Text)[0]))}}
		}
		hit = ""
		if err := h(context.Background(), &models.Update{Message: &m}); err != nil || hit != tc.want {
			t.Fatalf("got %q want %q: %v", hit, tc.want, err)
		}
	}
	app.Command("start", mark("bad"))
	if _, err = app.Handler(); err == nil {
		t.Fatal("duplicate command")
	}
}

func TestAppActionAndAutoRespond(t *testing.T) {
	action := keyboard.Action("Buy", "buy")
	b, err := action.WithData("123")
	if err != nil || *b.CallbackData != "buy:123" {
		t.Fatal(err)
	}
	if _, err = action.WithData(strings.Repeat("é", 31)); err == nil {
		t.Fatal("oversized data")
	}
	var calls, alerts atomic.Int32
	client, _ := botmock.New(func(method string, r *http.Request) (int, string) {
		var p api.AnswerCallbackQueryParams
		if method != "answerCallbackQuery" || json.NewDecoder(r.Body).Decode(&p) != nil {
			t.Error(method)
		}
		if p.ShowAlert != nil && *p.ShowAlert {
			alerts.Add(1)
		}
		calls.Add(1)
		return 200, `{"ok":true,"result":true}`
	})
	app := New(client)
	app.Use(AutoRespond())
	app.Button(action, func(c *Context) error {
		if c.Data() == "buy" {
			return nil
		}
		id, err := c.ArgInt64(0)
		if err != nil || id != 123 {
			t.Error(id, err)
		}
		if err = c.Alert("ok"); err != nil {
			return err
		}
		return c.Ack()
	})
	h, err := app.Handler()
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := range 40 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			data := "buy"
			if i%2 == 0 {
				data = *b.CallbackData
			}
			if err := h(context.Background(), &models.Update{CallbackQuery: &models.CallbackQuery{ID: "q", Data: &data}}); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if calls.Load() != 40 || alerts.Load() != 20 {
		t.Fatal(calls.Load(), alerts.Load())
	}
	app.Callback("buy", func(*Context) error { return nil })
	if _, err = app.Handler(); err == nil {
		t.Fatal("ambiguous action")
	}
}

func TestAppEditAndError(t *testing.T) {
	var methods []string
	client, _ := botmock.New(func(method string, r *http.Request) (int, string) {
		methods = append(methods, method)
		if method == "editMessageText" {
			return 400, `{"ok":false,"error_code":400,"description":"failed"}`
		}
		var p api.SendMessageParams
		if json.NewDecoder(r.Body).Decode(&p) != nil || p.ReplyParameters == nil || *p.ReplyParameters.MessageID != 9 {
			t.Error("missing reply")
		}
		return 200, `{"ok":true,"result":{"message_id":1}}`
	})
	app := New(client)
	var observed error
	app.OnError(func(_ *Context, e error) { observed = e })
	app.OnUnhandled(func(c *Context) error { return c.EditOrReply(Message("menu")) })
	h, err := app.Handler()
	if err != nil {
		t.Fatal(err)
	}
	m := &models.Message{MessageID: 9, Chat: &models.Chat{ID: 1}}
	if err = h(context.Background(), &models.Update{Message: m}); err != nil {
		t.Fatal(err)
	}
	q := &models.CallbackQuery{Message: models.Ptr(models.NewMaybeInaccessibleMessage(m))}
	err = h(context.Background(), &models.Update{CallbackQuery: q})
	if err == nil || err != observed || strings.Join(methods, ",") != "sendMessage,editMessageText" {
		t.Fatal(methods, err)
	}
}

func TestAppStartAndStop(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var order []string
	client, _ := botmock.New(func(method string, r *http.Request) (int, string) {
		order = append(order, method)
		cancel()
		return 200, `{"ok":true,"result":[]}`
	})
	app := New(client)
	app.OnStart(func(context.Context) error { order = append(order, "start"); return nil })
	app.OnShutdown(func(ctx context.Context) error { order = append(order, "stop"); return ctx.Err() })
	if err := app.Start(ctx); err != nil || strings.Join(order, ",") != "start,getUpdates,stop" {
		t.Fatal(err, order)
	}
}

func TestContextValuesAndCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := &Context{Context: ctx, Update: &models.Update{Message: &models.Message{MessageID: 1, Chat: &models.Chat{ID: 1}, Caption: models.Ptr("caption"), MessageThreadID: models.Ptr(int64(3))}}}
	a, b := NewKey[int](), NewKey[int]()
	a.Set(c, 4)
	if _, ok := b.Get(c); ok {
		t.Fatal("key collision")
	}
	if v, ok := a.Get(c); !ok || v != 4 || c.Text() != "caption" || c.ThreadID() != 3 {
		t.Fatal(v)
	}
	cancel()
	if !errors.Is(c.DeleteAfter(time.Hour), context.Canceled) {
		t.Fatal("not canceled")
	}
}

func TestMessageActionTargets(t *testing.T) {
	var method string
	var body map[string]json.RawMessage
	client, _ := botmock.New(func(name string, r *http.Request) (int, string) {
		method = name
		body = nil
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		switch name {
		case "forwardMessage", "sendMessage", "copyMessage":
			return 200, `{"ok":true,"result":{"message_id":11}}`
		default:
			return 200, `{"ok":true,"result":true}`
		}
	})
	c := &Context{Context: context.Background(), Client: client, Update: &models.Update{Message: &models.Message{Chat: &models.Chat{ID: 1}, MessageID: 7}}}
	for _, tc := range []struct {
		name string
		call func() error
	}{
		{"deleteMessage", c.Delete}, {"pinChatMessage", c.Pin}, {"unpinChatMessage", c.Unpin},
		{"editMessageReplyMarkup", c.RemoveKeyboard}, {"editMessageCaption", func() error { return c.EditCaption("changed") }},
		{"forwardMessage", func() error { return c.ForwardTo(models.NumericChatID(2)) }},
		{"copyMessage", func() error { return c.CopyTo(models.NumericChatID(2)) }},
	} {
		if err := tc.call(); err != nil {
			t.Fatal(err)
		}
		if method != tc.name || string(body["message_id"]) != "7" {
			t.Fatal(method, body)
		}
		if method == "copyMessage" || method == "forwardMessage" {
			if string(body["from_chat_id"]) != "1" || string(body["chat_id"]) != "2" {
				t.Fatal(body)
			}
		} else if string(body["chat_id"]) != "1" {
			t.Fatal(body)
		}
	}
	if err := c.EditOrSend(Message("menu")); err != nil || method != "sendMessage" || body["reply_parameters"] != nil {
		t.Fatal(method, err)
	}
	if err := c.Notify(models.ChatActionTyping); err != nil || method != "sendChatAction" {
		t.Fatal(method, err)
	}
	c.Update = &models.Update{CallbackQuery: &models.CallbackQuery{InlineMessageID: models.Ptr("inline")}}
	if err := c.RemoveKeyboard(); err != nil || string(body["inline_message_id"]) != `"inline"` || body["chat_id"] != nil {
		t.Fatal(err, body)
	}
}
