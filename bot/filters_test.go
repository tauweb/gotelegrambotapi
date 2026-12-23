package bot

import (
	"testing"

	"github.com/tauweb/gotelegrambotapi/models"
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
	text := "/ban@ExampleBot\t10m reason 😀 "
	entities := []*models.MessageEntity{{Type: models.MessageEntityBotCommand, Length: 15}}
	msg := &models.Message{Text: &text, Entities: &entities}
	want := ParsedCommand{Name: "ban", Username: "ExampleBot", Args: "10m reason 😀"}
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

func TestParseCommandText(t *testing.T) {
	cmd, ok := ParseCommandText("\u2003/ТоП@MyBot\tone  two\nthree ")
	if !ok || cmd != (ParsedCommand{Name: "ТоП", Username: "MyBot", Args: "one  two\nthree"}) {
		t.Fatalf("parsed %+v, ok=%v", cmd, ok)
	}
	if !cmd.AddressedTo("@mybot") || !cmd.AddressedTo("MYBOT") || cmd.AddressedTo("") || cmd.AddressedTo("other") {
		t.Fatal("wrong bot match")
	}
	for _, input := range []string{"", "/", "/x@", "/@bot", "/x@a@b", "text /x"} {
		if _, ok := ParseCommandText(input); ok {
			t.Errorf("accepted %q", input)
		}
	}
	text := "/go"
	if cmd, ok := ParseCommandText(text); !ok || !cmd.AddressedTo("") || !cmd.AddressedTo("bot") {
		t.Fatal("unqualified command")
	}
	if _, ok := ParseCommand(&models.Message{Text: &text}); ok {
		t.Fatal("missing entity accepted")
	}
}
