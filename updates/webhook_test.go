package updates

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tauweb/gotelegrambotapi/models"
)

func TestWebhookValidatesRequestBeforeDispatch(t *testing.T) {
	for _, tc := range []struct {
		name, method, secret, body string
		status                     int
	}{
		{"accepted", "POST", "private_key", `{"update_id":42}`, http.StatusOK},
		{"method", "GET", "private_key", `{"update_id":42}`, http.StatusMethodNotAllowed},
		{"secret", "POST", "wrong_key", `{"update_id":42}`, http.StatusForbidden},
		{"missing-id", "POST", "private_key", `{"message":{}}`, http.StatusBadRequest},
		{"trailing", "POST", "private_key", `{"update_id":42} {}`, http.StatusBadRequest},
		{"too-large", "POST", "private_key", `{"update_id":42,"extra":"` + strings.Repeat("x", 80) + `"}`, http.StatusRequestEntityTooLarge},
	} {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			handler, err := Webhook(WebhookOptions{SecretToken: "private_key", MaxBodyBytes: 64},
				func(_ context.Context, update *models.Update) error {
					called = true
					if update.UpdateID != 42 {
						t.Errorf("unexpected update: %+v", update)
					}
					return nil
				})
			if err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest(tc.method, "/telegram", strings.NewReader(tc.body))
			req.Header.Set(webhookSecretHeader, tc.secret)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tc.status || called != (tc.status == http.StatusOK) {
				t.Fatalf("status=%d called=%v body=%q", rec.Code, called, rec.Body.String())
			}
		})
	}
}

func TestWebhookReturnsGenericFailureWithoutAcknowledging(t *testing.T) {
	handler, err := Webhook(WebhookOptions{SecretToken: "private_key"}, func(context.Context, *models.Update) error {
		return errors.New("private database detail")
	})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/telegram", strings.NewReader(`{"update_id":42}`))
	req.Header.Set(webhookSecretHeader, "private_key")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "private database detail") {
		t.Fatalf("status=%d body=%q", rec.Code, rec.Body.String())
	}
}

func TestWebhookAcknowledgesConcurrentRequestsIndependently(t *testing.T) {
	firstStarted := make(chan struct{})
	releaseFirst := make(chan struct{})
	firstDone := make(chan int, 1)
	defer func() {
		if releaseFirst != nil {
			close(releaseFirst)
		}
	}()
	release := releaseFirst
	handler, err := Webhook(WebhookOptions{SecretToken: "private_key"}, func(_ context.Context, update *models.Update) error {
		if update.UpdateID == 42 {
			close(firstStarted)
			<-release
			return errors.New("handler failed")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	deliver := func(body string) int {
		req := httptest.NewRequest(http.MethodPost, "/telegram", strings.NewReader(body))
		req.Header.Set(webhookSecretHeader, "private_key")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code
	}

	go func() { firstDone <- deliver(`{"update_id":42}`) }()
	awaitWebhook(t, firstStarted)
	select {
	case status := <-firstDone:
		t.Fatalf("unfinished update was acknowledged: %d", status)
	default:
	}

	secondDone := make(chan int, 1)
	go func() { secondDone <- deliver(`{"update_id":43}`) }()
	if status := awaitWebhook(t, secondDone); status != http.StatusOK {
		t.Fatalf("second update status=%d", status)
	}
	close(releaseFirst)
	releaseFirst = nil
	if status := awaitWebhook(t, firstDone); status != http.StatusInternalServerError {
		t.Fatalf("failed first update status=%d", status)
	}
}

func awaitWebhook[T any](t *testing.T, item <-chan T) T {
	t.Helper()
	select {
	case value := <-item:
		return value
	case <-time.After(5 * time.Second):
		t.Fatal("webhook did not make progress")
		var zero T
		return zero
	}
}
