package gotelegrambotapi_test

import (
	"context"
	"github.com/tauweb/gotelegrambotapi/bot"
	"github.com/tauweb/gotelegrambotapi/botmock"
	"github.com/tauweb/gotelegrambotapi/deeplink"
	"github.com/tauweb/gotelegrambotapi/fsm"
	"github.com/tauweb/gotelegrambotapi/keyboard"
	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/ratelimit"
	"io"
	"log/slog"
	"net/http"
	"testing"
	"time"
)

func TestOptional(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var m fsm.Memory
	k := fsm.Key{UserID: 1}
	if !m.Transition(k, "", "name") || m.Transition(k, "", "wrong") || m.State(k) != "name" || !m.Transition(k, "name", "") {
		t.Fatal("transition")
	}
	link, err := deeplink.Start("@mybot", "abc")
	if err != nil || link != "https://t.me/mybot?start=abc" {
		t.Fatal(link, err)
	}
	row := keyboard.Row(keyboard.Callback("x", "x"))
	page, err := keyboard.Page([][]*models.InlineKeyboardButton{row, row}, 0, 1, "p")
	if err != nil || *page.InlineKeyboard[1][0].CallbackData != "p:1" {
		t.Fatal(err)
	}
	calls := 0
	c, err := botmock.New(func(method string, r *http.Request) (int, string) {
		if method != "sendMessage" {
			t.Fatal(method)
		}
		calls++
		return 200, `{"ok":true,"result":{"message_id":1}}`
	})
	if err != nil {
		t.Fatal(err)
	}
	h := bot.Chain(func(ctx context.Context, u *models.Update) error {
		_, e := c.SendText(ctx, models.NumericChatID(1), "hi")
		return e
	}, bot.Logging(slog.New(slog.NewTextHandler(io.Discard, nil))), bot.Authorize(bot.FromUser(1)))
	for _, id := range []int64{1, 2} {
		if err := h(ctx, &models.Update{Message: &models.Message{From: &models.User{ID: id}}}); err != nil {
			t.Fatal(err)
		}
	}
	if calls != 1 {
		t.Fatal(calls)
	}
	l := ratelimit.Limiter{Interval: time.Hour}
	if l.Wait(ctx) != nil {
		t.Fatal("wait")
	}
	cancel()
	if l.Wait(ctx) != context.Canceled || bot.Serve(ctx, &http.Server{}, time.Second) != context.Canceled {
		t.Fatal("cancel")
	}
}
