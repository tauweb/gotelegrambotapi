package gotelegrambotapi

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/tauweb/gotelegrambotapi/models"
)

func TestEditCallbackTextRejectsUnavailableTarget(t *testing.T) {
	client := fixtureClient(t, func(*http.Request) (*http.Response, error) {
		t.Fatal("sent a request for an unavailable callback message")
		return nil, nil
	})
	for _, query := range []*models.CallbackQuery{
		nil,
		{},
		{InlineMessageID: models.Ptr("")},
		{Message: models.Ptr(models.NewMaybeInaccessibleMessage(&models.InaccessibleMessage{
			Chat: &models.Chat{ID: 7}, MessageID: 12,
		}))},
	} {
		_, err := client.EditCallbackText(context.Background(), query, "Updated", nil)
		if !errors.Is(err, ErrCallbackMessageUnavailable) {
			t.Fatalf("got %v, want ErrCallbackMessageUnavailable", err)
		}
	}
}
