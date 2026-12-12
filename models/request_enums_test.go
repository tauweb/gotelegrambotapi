package models

import (
	"encoding/json"
	"testing"
)

func TestRequestEnums(t *testing.T) {
	for _, tt := range []struct {
		value any
		want  string
	}{
		{ParseModeHTML, `"HTML"`},
		{ParseModeMarkdownV2, `"MarkdownV2"`},
		{ParseModeMarkdown, `"Markdown"`},
		{ChatActionTyping, `"typing"`},
		{ChatActionUploadVideoNote, `"upload_video_note"`},
		{PollTypeQuiz, `"quiz"`},
		{StickerFormatAnimated, `"animated"`},
		{StickerTypeCustomEmoji, `"custom_emoji"`},
		{CallbackQueryModeInline, `"inline"`},
		{MessageEntityBotCommand, `"bot_command"`},
	} {
		got, err := json.Marshal(tt.value)
		if err != nil || string(got) != tt.want {
			t.Errorf("got %s (%v), want %s", got, err, tt.want)
		}
	}
	for _, invalid := range []any{ParseMode("plain"), ParseMode(""), ChatAction("upload"), ChatAction(""), PollType("survey"), StickerFormat("png")} {
		if _, err := json.Marshal(invalid); err == nil {
			t.Errorf("expected %q to be rejected", invalid)
		}
	}
	for _, invalid := range []any{StickerType("static"), CallbackQueryMode("message")} {
		if _, err := json.Marshal(invalid); err == nil {
			t.Errorf("expected %q to be rejected", invalid)
		}
	}
}

func TestMessageEntityTypeKeepsUnknownValues(t *testing.T) {
	var entity MessageEntity
	if err := json.Unmarshal([]byte(`{"type":"future_entity","offset":0,"length":2}`), &entity); err != nil {
		t.Fatal(err)
	}
	if entity.Type != MessageEntityType("future_entity") {
		t.Fatalf("unexpected entity type %q", entity.Type)
	}
}

func TestChatAndPollTypesDecodeUnknownValues(t *testing.T) {
	var update Update
	data := `{"update_id":1,"message":{"chat":{"type":"future_chat"},"poll":{"type":"future_poll"}}}`
	if err := json.Unmarshal([]byte(data), &update); err != nil {
		t.Fatal(err)
	}
	if update.Message.Chat.Type != ChatType("future_chat") ||
		update.Message.Poll.Type != PollType("future_poll") {
		t.Fatalf("unexpected decoded message: %+v", update.Message)
	}
}
