package bot

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tauweb/gotelegrambotapi/botmock"
	"github.com/tauweb/gotelegrambotapi/keyboard"
	"github.com/tauweb/gotelegrambotapi/models"
)

func TestEditBuilder(t *testing.T) {
	b := Message("👍").Bold("ok").NoPreview().Keyboard(keyboard.NewInline().Callback("yes", "y").Build())
	p, err := b.BuildEdit(models.NumericChatID(7), 10)
	if err != nil || *p.MessageID != 10 || (*p.Entities)[0].Offset != 2 || !*p.LinkPreviewOptions.IsDisabled || p.ReplyMarkup == nil {
		t.Fatal(err, p)
	}
	for _, bad := range []*MessageBuilder{nil, Message("x").Silent(), Message("x").ReplyKeyboard(keyboard.NewReply().Text("a").Build()), Message(strings.Repeat("x", 4097))} {
		if _, err := bad.BuildEdit(models.NumericChatID(1), 2); err == nil {
			t.Fatal("invalid edit accepted")
		}
	}
	client, err := botmock.New(func(method string, r *http.Request) (int, string) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || method != "editMessageText" || body["inline_message_id"] != "inline" || body["chat_id"] != nil || body["text"] != "👍ok" || body["entities"] == nil || body["reply_markup"] == nil {
			t.Fatal(err, body)
		}
		return 200, `{"ok":true,"result":true}`
	})
	if err != nil {
		t.Fatal(err)
	}
	c := &Context{context.Background(), client, &models.Update{CallbackQuery: &models.CallbackQuery{InlineMessageID: models.Ptr("inline")}}}
	if err := c.EditMessage(b); err != nil {
		t.Fatal(err)
	}
}

func TestFlood(t *testing.T) {
	var passed, blocked atomic.Int32
	limit, err := AntiFlood(3, time.Minute, func(context.Context, *models.Update) error { blocked.Add(1); return nil })
	if err != nil {
		t.Fatal(err)
	}
	h := limit(func(context.Context, *models.Update) error { passed.Add(1); return nil })
	u := &models.Update{Message: &models.Message{From: &models.User{ID: 1}}}
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() { defer wg.Done(); h(context.Background(), u) }()
	}
	wg.Wait()
	u.Message.SuccessfulPayment = &models.SuccessfulPayment{}
	h(context.Background(), u)
	h(context.Background(), &models.Update{CallbackQuery: &models.CallbackQuery{From: &models.User{ID: 2}}})
	if passed.Load() != 5 || blocked.Load() != 17 {
		t.Fatal(passed.Load(), blocked.Load())
	}
}

func TestRouteAccessLog(t *testing.T) {
	client, err := botmock.New(func(string, *http.Request) (int, string) {
		return 200, `{"ok":true,"result":{"status":"administrator","user":{"id":7},"can_delete_messages":true}}`
	})
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	allowed := 0
	h := Chain(func(context.Context, *models.Update) error { allowed++; return nil }, RouteLogging(slog.New(slog.NewTextHandler(&buf, nil)), "moderate"), RequireAdmin(client, models.NumericChatID(-1), func(a *models.ChatMemberAdministrator) bool { return a.CanDeleteMessages }, nil))
	u := &models.Update{Message: &models.Message{From: &models.User{ID: 7}, Text: models.Ptr("private")}}
	if err := h(context.Background(), u); err != nil {
		t.Fatal(err)
	}
	u.Message.SenderChat = &models.Chat{ID: -2}
	if err := h(context.Background(), u); err != nil || allowed != 1 || strings.Contains(buf.String(), "private") || !strings.Contains(buf.String(), "route=moderate") {
		t.Fatal(err, allowed, buf.String())
	}
}

func TestRunShutdown(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	fail := errors.New("failed drain")
	var order string
	err := Run(ctx, time.Second, func(run context.Context) error { cancel(); <-run.Done(); return run.Err() },
		func(drain context.Context) error {
			if drain.Err() != nil {
				t.Fatal(drain.Err())
			}
			order += "a"
			return fail
		},
		func(context.Context) error { order += "b"; return nil })
	if !errors.Is(err, fail) || errors.Is(err, context.Canceled) || order != "ab" {
		t.Fatal(order, err)
	}
}
