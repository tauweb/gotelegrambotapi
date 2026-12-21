package patterns_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tg "github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/bot"
	"github.com/tauweb/gotelegrambotapi/botmock"
	"github.com/tauweb/gotelegrambotapi/fsm"
	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/updates"
)

// Serve one authenticated endpoint. Only replay synthetic updates into a test handler.
func TestWebhookReplay(t *testing.T) {
	var log bytes.Buffer
	handled := 0
	consume := bot.Deduplicate(time.Minute)(func(ctx context.Context, u *models.Update) error {
		handled++
		return nil
	})
	const secret = "local-test-secret"
	endpoint, err := updates.Webhook(updates.WebhookOptions{SecretToken: secret, RequireJSON: true}, updates.Record(&log, consume))
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		req := httptest.NewRequest(http.MethodPost, "/updates", strings.NewReader(`{"update_id":17,"message":{"message_id":3,"text":"Hello"}}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Telegram-Bot-Api-Secret-Token", secret)
		w := httptest.NewRecorder()
		endpoint.ServeHTTP(w, req)
		if w.Code/100 != 2 {
			t.Fatal(w.Code)
		}
	}
	// Recording precedes deduplication, so both deliveries are available for diagnostics.
	replayed := 0
	err = updates.Replay(context.Background(), &log, 1<<20, func(ctx context.Context, u *models.Update) error {
		replayed++
		if u.UpdateID != 17 {
			return errors.New("unexpected update")
		}
		return nil
	})
	if err != nil || handled != 1 || replayed != 2 {
		t.Fatal(handled, replayed, err)
	}
}

// Keep updates for a chat ordered while different chats can run in parallel.
func TestWorkerPolling(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	client, err := botmock.New(func(method string, r *http.Request) (int, string) {
		calls++
		if calls == 1 {
			return 200, `{"ok":true,"result":[{"update_id":1,"message":{"chat":{"id":8}}},{"update_id":2,"message":{"chat":{"id":9}}},{"update_id":3,"message":{"chat":{"id":8}}}]}`
		}
		cancel()
		return 200, `{"ok":true,"result":[]}`
	})
	if err != nil {
		t.Fatal(err)
	}
	opts := updates.DefaultPollOptions()
	opts.Workers = 2
	opts.WorkerKey = bot.ChatKey
	opts.AllowedUpdates = updates.Allow(updates.Message)
	var chatEight []int64
	offset, err := updates.Poll(ctx, client, 0, opts, func(ctx context.Context, u *models.Update) error {
		if bot.ChatKey(u) == 8 {
			chatEight = append(chatEight, u.UpdateID)
		}
		return nil
	})
	if !errors.Is(err, context.Canceled) || offset != 4 || len(chatEight) != 2 || chatEight[0] != 1 || chatEight[1] != 3 {
		t.Fatal(offset, chatEight, err)
	}
}

// A file-backed Conversation persists the step name. Keep business data in your own store.
func TestResumeConversation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	mock := botmock.NewBot(t)
	open := func() {
		store, err := fsm.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		flow := bot.Conversation{
			Store: store, Start: bot.Command("survey", ""), Cancel: bot.Command("cancel", ""),
			Begin: func(ctx context.Context, u *models.Update) (string, error) {
				_, err := mock.Client.ReplyText(ctx, u.Message, "Favorite color?")
				return "color", err
			},
			Steps: map[string]bot.Step{"color": func(ctx context.Context, u *models.Update) (string, error) {
				if u.Message == nil || u.Message.Text == nil {
					return "color", nil
				}
				_, err := mock.Client.ReplyText(ctx, u.Message, "You chose "+*u.Message.Text)
				return "", err
			}},
		}
		mock.Bind(flow.Handler(nil))
	}
	open()
	mock.SendCommand("survey")
	mock.ExpectReply("Favorite color?")
	open() // Simulate restart with the same state file.
	mock.SendText("green")
	mock.ExpectReply("You chose green")
}

// Inject a failing transport. The breaker blocks subsequent calls during cooldown.
func TestClientLimits(t *testing.T) {
	breaker, err := tg.NewCircuitBreaker(1, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	client, err := tg.New(tg.Config{Token: "1:mock", Breaker: breaker, MaxResponseBytes: 4096,
		HTTPClient: &http.Client{Transport: botmock.Respond(func(string, *http.Request) (int, string) {
			calls++
			return 503, `{"ok":false,"error_code":503,"description":"unavailable"}`
		})},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.GetMe(context.Background()); err == nil {
		t.Fatal("expected service failure")
	}
	if _, err := client.GetMe(context.Background()); !errors.Is(err, tg.ErrCircuitOpen) || calls != 1 {
		t.Fatal(err, calls)
	}
}
