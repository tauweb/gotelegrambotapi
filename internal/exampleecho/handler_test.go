package exampleecho

import (
	"context"
	"errors"
	"slices"
	"testing"

	telegram "github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/models"
)

type menuAPI struct {
	calls     []string
	answerErr error
	editErr   error
}

func (f *menuAPI) SendMessage(context.Context, *telegram.SendMessageParams) (*models.Message, error) {
	f.calls = append(f.calls, "send")
	return nil, nil
}

func (f *menuAPI) AnswerCallback(context.Context, *models.CallbackQuery, string, bool) error {
	f.calls = append(f.calls, "answer")
	return f.answerErr
}

func (f *menuAPI) EditCallbackText(context.Context, *models.CallbackQuery, string, *models.InlineKeyboardMarkup) (models.MessageOrTrue, error) {
	f.calls = append(f.calls, "edit")
	return models.MessageOrTrue{}, f.editErr
}

func TestMenuHandlerErrorPolicy(t *testing.T) {
	failed := errors.New("request failed")
	for _, tt := range []struct {
		name               string
		answerErr, editErr error
		wantErr            error
		wantCalls          []string
	}{
		{"failed acknowledgement", failed, nil, failed, []string{"answer"}},
		{"failed edit", nil, failed, failed, []string{"answer", "edit"}},
		{"unavailable message", nil, telegram.ErrCallbackMessageUnavailable, nil, []string{"answer", "edit"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client := &menuAPI{answerErr: tt.answerErr, editErr: tt.editErr}
			handle, err := Handler(client)
			if err != nil {
				t.Fatal(err)
			}
			update := &models.Update{CallbackQuery: &models.CallbackQuery{Data: models.Ptr(showDetails)}}
			err = handle(context.Background(), update)
			if !errors.Is(err, tt.wantErr) || !slices.Equal(client.calls, tt.wantCalls) {
				t.Fatalf("calls=%v err=%v, want %v and %v", client.calls, err, tt.wantCalls, tt.wantErr)
			}
		})
	}
}
