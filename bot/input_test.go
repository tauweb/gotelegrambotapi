package bot

import (
	"regexp"
	"testing"

	"github.com/tauweb/gotelegrambotapi/models"
)

func TestTextFilters(t *testing.T) {
	text := " /ТоП@MyBot  abc"
	u := &models.Update{Message: &models.Message{Text: &text}}
	for _, match := range []Filter{TextExact(text), TextPrefix(" /"), TextContains("@My"), TextMatch(regexp.MustCompile("abc$").MatchString), CommandText("mybot", "start", "/топ")} {
		if !match(u) || match(nil) || match(&models.Update{EditedMessage: u.Message}) || match(&models.Update{Message: &models.Message{Caption: &text}}) {
			t.Fatal("unexpected message match")
		}
	}
	if CommandText("other", "топ")(u) || CommandText("mybot", "то")(u) || TextMatch(nil)(u) {
		t.Fatal("unexpected command or nil predicate match")
	}
}

func TestTypedCallbackFields(t *testing.T) {
	action, f, ok := ParseCallback("vote:-9000000001:2", 2, "skip", "vote")
	id, e := f.Int64(0)
	page, pe := f.Int(1)
	if !ok || action != "vote" || id != -9000000001 || page != 2 || e != nil || pe != nil {
		t.Fatal(action, f, e, pe)
	}
	for _, data := range []string{"vote", "vote:1", "vote:1:2:3", "voter:1:2"} {
		if _, _, ok := ParseCallback(data, 2, "vote"); ok {
			t.Fatal(data)
		}
	}
	_, bad, _ := ParseCallback("vote::9223372036854775808", 2, "vote")
	for _, i := range []int{-1, 0, 1, 2} {
		if _, err := bad.Int64(i); err == nil {
			t.Fatal(i)
		}
	}
}

func TestInspectMessage(t *testing.T) {
	if _, ok := InspectMessage(nil); ok {
		t.Fatal("nil message")
	}
	m := &models.Message{MessageID: 2, Chat: &models.Chat{ID: -1}, From: &models.User{ID: 5, LanguageCode: models.Ptr("en")}, Caption: models.Ptr("caption"), ReplyToMessage: &models.Message{MessageID: 1, SenderChat: &models.Chat{ID: -2}}}
	ctx := &Context{Update: &models.Update{Message: m}}
	info, ok := ctx.MessageInfo()
	if !ok || info.SenderID != 5 || info.SenderLanguage != "en" || info.ReplyMessageID != 1 || !info.HasReply || info.TextOrCaption() != "caption" {
		t.Fatal(info)
	}
	if u, anonymous := ReplySender(m); u != nil || !anonymous {
		t.Fatal(u, anonymous)
	}
}
