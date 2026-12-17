package bot

import (
	"context"
	"github.com/tauweb/gotelegrambotapi/models"
	"testing"
)

func TestExtras(t *testing.T) {
	u := &models.Update{EditedMessage: &models.Message{From: &models.User{ID: 3}, Chat: &models.Chat{ID: 4}, Document: &models.Document{}, ReplyToMessage: &models.Message{}}}
	if !All(Edited, Reply, Media, FromUser(3), InChatID(4))(u) {
		t.Fatal("filters")
	}
	if v, ok := CallbackInt64(&models.CallbackQuery{Data: models.Ptr("page:42")}, "page"); !ok || v != 42 {
		t.Fatal(v)
	}
	err := WithUpdate(Recover(func(ctx context.Context, _ *models.Update) error {
		if ChatFromContext(ctx).ID != 4 || UserFromContext(ctx).ID != 3 {
			t.Fatal("context")
		}
		panic("test")
	}))(context.Background(), u)
	if err != ErrPanic {
		t.Fatal(err)
	}
}
