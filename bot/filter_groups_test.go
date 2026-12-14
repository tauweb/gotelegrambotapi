package bot

import (
	"testing"

	"github.com/tauweb/gotelegrambotapi/models"
)

func TestInChat(t *testing.T) {
	private := &models.Chat{Type: models.ChatTypePrivate}
	group := &models.Chat{Type: models.ChatTypeGroup}
	test := InChat(models.ChatTypePrivate)
	for _, tt := range []struct {
		update *models.Update
		want   bool
	}{
		{nil, false},
		{&models.Update{Message: &models.Message{Chat: private}}, true},
		{&models.Update{EditedMessage: &models.Message{Chat: group}}, false},
		{&models.Update{CallbackQuery: &models.CallbackQuery{
			Message: models.Ptr(models.NewMaybeInaccessibleMessage(&models.InaccessibleMessage{Chat: private})),
		}}, true},
		{&models.Update{CallbackQuery: &models.CallbackQuery{InlineMessageID: models.Ptr("inline")}}, false},
	} {
		if got := test(tt.update); got != tt.want {
			t.Errorf("InChat(%+v) = %t, want %t", tt.update, got, tt.want)
		}
	}
}

func TestFilterComposition(t *testing.T) {
	yes := func(*models.Update) bool { return true }
	no := func(*models.Update) bool { return false }
	unreachable := func(*models.Update) bool {
		t.Fatal("filter did not short-circuit")
		return false
	}
	input := &models.Update{}
	if !All(yes, Not(no))(input) || All(no, unreachable)(input) ||
		!Any(nil, yes, unreachable)(input) || Any(nil, no)(input) ||
		!All()(input) || Any()(input) || !Not(nil)(input) {
		t.Fatal("unexpected filter composition result")
	}
}
