package gotelegrambotapi

import (
	"context"
	"errors"
	"io"
	"net/http"
	"testing"

	"github.com/tauweb/gotelegrambotapi/models"
)

func TestGetUpdatesRawPreservesNestedFields(t *testing.T) {
	const update = `{"update_id":42,"message":{"message_id":7,"future_field":{"extra":9007199254740993}}}`
	const want = `{"offset":42,"timeout":20,"allowed_updates":["message"]}`
	calls := 0
	client := fixtureClient(t, func(req *http.Request) (*http.Response, error) {
		calls++
		body, err := io.ReadAll(req.Body)
		if err != nil || string(body) != want || req.URL.Path != "/backend/bot"+testToken+"/getUpdates" {
			t.Fatalf("unexpected polling request %s %s (%v)", req.URL.Path, body, err)
		}
		return response(http.StatusOK, `{"ok":true,"result":[`+update+`]}`), nil
	})
	batch, err := client.GetUpdatesRaw(context.Background(), &GetUpdatesParams{
		Offset: models.Ptr(int64(42)), Timeout: models.Ptr(int64(20)),
		AllowedUpdates: models.Ptr([]string{"message"}),
	})
	if err != nil || calls != 1 || len(batch) != 1 || string(batch[0]) != update {
		t.Fatalf("unexpected batch %s after %d requests (%v)", batch, calls, err)
	}
}

func TestGetUpdatesRawPropagatesTelegramErrors(t *testing.T) {
	client := fixtureClient(t, func(req *http.Request) (*http.Response, error) {
		body, err := io.ReadAll(req.Body)
		if err != nil || string(body) != "{}" {
			t.Fatalf("nil params encoded as %s (%v)", body, err)
		}
		return response(http.StatusConflict, `{"ok":false,"error_code":409,"description":"Conflict"}`), nil
	})
	batch, err := client.GetUpdatesRaw(context.Background(), nil)
	var apiErr *APIError
	if batch != nil || !errors.As(err, &apiErr) {
		t.Fatalf("expected a Telegram API error, got %s (%v)", batch, err)
	}
}
