package bot

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/tauweb/gotelegrambotapi/botmock"
	"github.com/tauweb/gotelegrambotapi/models"
)

func TestBlankChunks(t *testing.T) {
	chat := models.NumericChatID(1)
	text := strings.Repeat("x", messageLimit)
	for _, s := range []string{text + "\n", strings.Repeat(" ", messageLimit) + text} {
		p := Message(s).ReplyTo(7).Keyboard(&models.InlineKeyboardMarkup{}).Build(chat)
		parts := splitMessage(p)
		if len(parts) != 1 || parts[0].Text != text || parts[0].ReplyMarkup == nil || parts[0].ReplyParameters == nil {
			t.Fatal("lost content or delivery options")
		}
	}
	if err := (&Context{}).sendParts(Message(" \n").Build(chat)); err == nil {
		t.Fatal("accepted blank text")
	}
}

func TestMessageBoundaries(t *testing.T) {
	for _, emoji := range []string{"👍🏽", "👨‍👩‍👧‍👦", "🇷🇺", "❤️", "e\u0301"} {
		prefix := strings.Repeat("я", 4095)
		text := prefix + emoji + "!"
		if cut := chunkEnd(text); text[:cut] != prefix {
			t.Fatalf("split %q at %d", emoji, cut)
		}
	}
	full := strings.Repeat("👍", 4096)
	if chunkEnd(full+"!") != len(full) {
		t.Fatal("incorrect emoji limit")
	}
	line := strings.Repeat("x", 3900) + "\n"
	if chunkEnd(line+strings.Repeat("a", 300)) != len(line) {
		t.Fatal("missed newline")
	}
}

func TestSplitLink(t *testing.T) {
	p := Message("👍").Link(strings.Repeat("a", 8200), "https://example.org").Bold("!").Silent().Protect().NoPreview().ReplyTo(7).Keyboard(&models.InlineKeyboardMarkup{}).Build(models.NumericChatID(1))
	parts := splitMessage(p)
	if len(parts) != 3 {
		t.Fatal(len(parts))
	}
	var text strings.Builder
	for i, v := range parts {
		text.WriteString(v.Text)
		if (v.ReplyMarkup != nil) != (i == 2) || (v.ReplyParameters != nil) != (i == 0) || v.DisableNotification == nil || v.ProtectContent == nil || v.LinkPreviewOptions == nil {
			t.Fatal(i, v)
		}
		e := (*v.Entities)[0]
		if e.Offset != []int64{2, 0, 0}[i] || e.Length != []int64{4095, 4096, 9}[i] || *e.URL != "https://example.org" {
			t.Fatal(i, e)
		}
	}
	if text.String() != p.Text || (*parts[2].Entities)[1].Offset != 9 || (*p.Entities)[0].Length != 8200 {
		t.Fatal("text or spans changed")
	}
}

func TestSendTextPartialFailure(t *testing.T) {
	calls := 0
	client, err := botmock.New(func(method string, r *http.Request) (int, string) {
		calls++
		var p struct{ Text string }
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil || len(p.Text) != 4096 || method != "sendMessage" {
			t.Fatal(err, method, len(p.Text))
		}
		if calls == 2 {
			return 400, `{"ok":false,"error_code":400,"description":"failed"}`
		}
		return 200, `{"ok":true,"result":{"message_id":1}}`
	})
	if err != nil {
		t.Fatal(err)
	}
	c := &Context{context.Background(), client, &models.Update{Message: &models.Message{Chat: &models.Chat{ID: 7}}}}
	err = c.SendText(strings.Repeat("x", 8200))
	if calls != 2 || err == nil || !strings.Contains(err.Error(), "1 of 3") {
		t.Fatal(calls, err)
	}
}
