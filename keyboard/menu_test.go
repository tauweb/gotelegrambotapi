package keyboard

import (
	"strings"
	"testing"

	"github.com/tauweb/gotelegrambotapi/models"
)

func TestMenuCopiesAndValidation(t *testing.T) {
	base := Action("Buy", "buy")
	item := base.Success().Icon("42").Text("Sword").DataInt64(12)
	kb, err := NewMenu().Grid(2, item, base.Danger(), base.Primary()).Row(base).Build()
	if err != nil {
		t.Fatal(err)
	}
	rows := kb.InlineKeyboard
	if len(rows) != 3 || len(rows[0]) != 2 || len(rows[1]) != 1 {
		t.Fatal(rows)
	}
	first, last := rows[0][0], rows[2][0]
	if *first.CallbackData != "buy:12" || first.Text != "Sword" || *first.Style != models.ButtonStyleSuccess || *first.IconCustomEmojiID != "42" || last.Text != "Buy" || last.Style != nil || last.IconCustomEmojiID != nil || *last.CallbackData != "buy" {
		t.Fatal(first, last)
	}
	if _, err := Menu(Line(base), Line(base, base.Data("a:b"))); err == nil || !strings.Contains(err.Error(), "row 2 column 2") {
		t.Fatal(err)
	}
	if _, err := Grid(0, base); err == nil {
		t.Fatal("zero width")
	}
	if _, err := base.Data(strings.Repeat("é", 30)).WithData(); err != nil {
		t.Fatal(err)
	}
	if _, err := NewInline().Callback("bad", strings.Repeat("é", 33)).BuildChecked(); err == nil {
		t.Fatal("oversized callback")
	}
	mixed := URL("bad", "https://example.org")
	mixed.CallbackData = models.Ptr("id")
	if err := ValidateInline(Inline(Row(mixed))); err == nil {
		t.Fatal("ambiguous button")
	}
	if err := ValidateInline(Inline(Row(Login("login", "https://example.org"), Query("search", ""), QueryChat("here", "x"), CopyText("copy", "hi")))); err != nil {
		t.Fatal(err)
	}
}
func TestReplyOptions(t *testing.T) {
	k := NewReply().RequestLocation("map").RequestPoll("poll").Row().RequestUser("user", models.KeyboardButtonRequestUsers{RequestID: 1}).RequestChat("chat", models.KeyboardButtonRequestChat{RequestID: 2}).Persistent().Selective().Placeholder("choose").Build()
	if !*k.IsPersistent || !*k.Selective || *k.InputFieldPlaceholder != "choose" || !*k.Keyboard[0][0].RequestLocation || k.Keyboard[0][1].RequestPoll == nil || k.Keyboard[1][1].RequestChat.RequestID != 2 {
		t.Fatal(k)
	}
}

func TestCheckedReply(t *testing.T) {
	b := RequestContact("contact")
	b.RequestLocation = models.Ptr(true)
	if _, err := NewReply().Button(b).BuildChecked(); err == nil {
		t.Fatal("conflicting actions")
	}
	if _, err := NewReply().Text("help").WebApp("app", "https://example.org").BuildChecked(); err != nil {
		t.Fatal(err)
	}
}
