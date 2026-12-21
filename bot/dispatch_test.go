package bot

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/tauweb/gotelegrambotapi/botmock"
	"github.com/tauweb/gotelegrambotapi/keyboard"
	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/updates"
)

func TestDispatchPrecedenceAndTrigger(t *testing.T) {
	client, _ := botmock.New(func(string, *http.Request) (int, string) { t.Fatal("unexpected request"); return 0, "" })
	a := New(client)
	var trace []string
	mw := func(label string) Middleware {
		return func(next updates.Handler) updates.Handler {
			return func(ctx context.Context, u *models.Update) error { trace = append(trace, label); return next(ctx, u) }
		}
	}
	hit := func(s string) Handler { return func(c *Context) error { trace = append(trace, s); return nil } }
	a.Use(mw("global"))
	a.OnText(hit("text"))
	a.OnCallback(hit("stale"))
	a.OnMedia(hit("media"))
	a.OnPhoto(hit("photo"))
	a.OnUnhandled(hit("other"))
	a.ReplyButton(keyboard.Text("Go"), func(c *Context) error { return a.Trigger("start", c) })
	a.Group(mw("group")).Command("start", func(c *Context) error {
		if err := a.Trigger("start", c); err == nil {
			t.Fatal("nested trigger")
		}
		return hit("start")(c)
	}, mw("auth"))
	b := keyboard.Action("go", "go")
	a.Button(b, func(c *Context) error {
		data, err := c.ArgDecoded(0)
		if err != nil || data != "a:b" || c.Action() != "go" || c.Payload() == "" {
			t.Fatal(err, c.Data())
		}
		return hit("go")(c)
	}, mw("buy"))
	btn, err := b.DataEncoded("a:b").WithData()
	if err != nil {
		t.Fatal(err)
	}
	handler, err := a.Handler()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		u    models.Update
		want string
	}{
		{models.Update{Message: &models.Message{Text: models.Ptr("Go")}}, "global,group,auth,start"},
		{models.Update{Message: &models.Message{Text: models.Ptr("Go!")}}, "global,text"},
		{models.Update{CallbackQuery: &models.CallbackQuery{Data: btn.CallbackData}}, "global,buy,go"},
		{models.Update{CallbackQuery: &models.CallbackQuery{Data: models.Ptr("old")}}, "global,stale"},
		{models.Update{Message: &models.Message{Photo: &[]*models.PhotoSize{{}}}}, "global,photo"},
		{models.Update{Message: &models.Message{Audio: &models.Audio{}}}, "global,media"},
	} {
		trace = nil
		if err := handler(context.Background(), &tc.u); err != nil || strings.Join(trace, ",") != tc.want {
			t.Fatal(trace, tc.want, err)
		}
	}
	a.ReplyButton(keyboard.RequestContact("Phone"), hit("wrong"))
	if _, err = a.Handler(); err == nil {
		t.Fatal("non-text button accepted")
	}
}

func TestQueryAndKeyboardRequests(t *testing.T) {
	var method string
	var params map[string]json.RawMessage
	client, _ := botmock.New(func(name string, r *http.Request) (int, string) {
		method = name
		params = nil
		if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
			t.Fatal(err)
		}
		if name == "sendMessage" {
			return 200, `{"ok":true,"result":{"message_id":1}}`
		}
		return 200, `{"ok":true,"result":true}`
	})
	c := &Context{Context: context.Background(), Client: client, Update: &models.Update{Message: &models.Message{Chat: &models.Chat{ID: 1}}}}
	if err := c.ForceReply("name"); err != nil || string(params["reply_markup"]) != `{"force_reply":true}` {
		t.Fatal(err, string(params["reply_markup"]))
	}
	if err := c.RemoveReplyKeyboard("done"); err != nil || string(params["reply_markup"]) != `{"remove_keyboard":true}` {
		t.Fatal(err)
	}
	if err := c.Accept(); err == nil {
		t.Fatal("missing checkout")
	}
	c.Update = &models.Update{PreCheckoutQuery: &models.PreCheckoutQuery{ID: "q"}}
	if err := c.Accept(); err != nil || method != "answerPreCheckoutQuery" || string(params["ok"]) != "true" {
		t.Fatal(err, params)
	}
	if err := c.Reject("no"); err != nil || string(params["error_message"]) != `"no"` {
		t.Fatal(err)
	}
	c.Update = &models.Update{ShippingQuery: &models.ShippingQuery{ID: "s"}}
	if err := c.AnswerShipping(&models.ShippingOption{ID: "test"}); err != nil || method != "answerShippingQuery" || string(params["ok"]) != "true" {
		t.Fatal(err)
	}
	c.Update = &models.Update{InlineQuery: &models.InlineQuery{ID: "i"}}
	if err := c.AnswerInline(); err != nil || method != "answerInlineQuery" || string(params["results"]) != "[]" {
		t.Fatal(err)
	}
}
