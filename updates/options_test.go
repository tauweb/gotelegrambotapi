package updates

import (
	"context"
	"errors"
	"github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/models"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRetryCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	client := pollFunc(func(context.Context, *gotelegrambotapi.GetUpdatesParams) ([]*models.Update, error) {
		return nil, &gotelegrambotapi.ProtocolError{StatusCode: 503}
	})
	offset, err := Poll(ctx, client, 7, PollOptions{MaxRetries: 1, OnRetry: func(i int, d time.Duration) {
		if i != 1 || d < time.Second/2 || d >= time.Second {
			t.Fatal(i, d)
		}
		cancel()
	}}, func(context.Context, *models.Update) error { return nil })
	if offset != 7 || !errors.Is(err, context.Canceled) {
		t.Fatal(offset, err)
	}
}
func TestWebhookOptions(t *testing.T) {
	stage := ""
	h, err := Webhook(WebhookOptions{SecretToken: "abc", RequireJSON: true, HandlerTimeout: time.Second, OnError: func(s string, _ error) { stage = s }}, func(ctx context.Context, _ *models.Update) error {
		if _, ok := ctx.Deadline(); !ok {
			t.Fatal("missing deadline")
		}
		return errors.New("failed")
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		kind, body, stage string
		code              int
	}{{"text/plain", "{}", "", 415}, {"application/json", "{}", "decode", 400}, {"application/json; charset=utf-8", `{"update_id":1}`, "handler", 500}} {
		r := httptest.NewRequest("POST", "/", strings.NewReader(tc.body))
		r.Header.Set(webhookSecretHeader, "abc")
		r.Header.Set("Content-Type", tc.kind)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.code || stage != tc.stage {
			t.Fatal(w.Code, stage)
		}
	}
}
func FuzzWebhookUpdate(f *testing.F) {
	f.Add(`{"update_id":1,"future":true}`)
	f.Fuzz(func(t *testing.T, s string) {
		u, err := decodeUpdate(strings.NewReader(s))
		if err == nil && !validUpdateID(u.UpdateID) {
			t.Fatal(u.UpdateID)
		}
	})
}
