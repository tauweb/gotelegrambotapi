package bot

import (
	"testing"

	"github.com/tauweb/telegrambotapi/models"
)

func TestCommand(t *testing.T) {
	match := Command("start", "ExampleBot")
	for _, tt := range []struct {
		text string
		size int64
		want bool
	}{
		{"/start hello", 6, true},
		{"/start@EXAMPLEBOT\nhello", 17, true},
		{"/start@OtherBot", 15, false},
		{"/starter", 8, false},
		{"/start", 0, false},
	} {
		entities := []*models.MessageEntity{{Type: models.MessageEntityBotCommand, Length: tt.size}}
		update := &models.Update{Message: &models.Message{Text: &tt.text, Entities: &entities}}
		if got := match(update); got != tt.want {
			t.Errorf("Command(%q) = %t, want %t", tt.text, got, tt.want)
		}
	}
}

func TestParseCommand(t *testing.T) {
	text := "/ban@ExampleBot\t10m причина 😀 "
	entities := []*models.MessageEntity{{Type: models.MessageEntityBotCommand, Length: 15}}
	msg := &models.Message{Text: &text, Entities: &entities}
	want := ParsedCommand{Name: "ban", Username: "ExampleBot", Args: "10m причина 😀"}
	if got, ok := ParseCommand(msg); !ok || got != want {
		t.Fatalf("got %+v (%t), want %+v", got, ok, want)
	}
	entities[0].Length--
	if _, ok := ParseCommand(msg); ok {
		t.Fatal("accepted a partial command entity")
	}
}

func TestCallbackData(t *testing.T) {
	data := "page:2"
	update := &models.Update{CallbackQuery: &models.CallbackQuery{Data: &data}}
	if !CallbackData(data)(update) || CallbackData("page:")(update) || CallbackData("")(&models.Update{}) {
		t.Fatal("expected an exact callback data match")
	}
}
