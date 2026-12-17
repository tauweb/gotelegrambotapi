package keyboard

import (
	"github.com/tauweb/gotelegrambotapi/models"
	"testing"
)

func TestPaginateVisible(t *testing.T) {
	calls := 0
	p, err := Paginate([]string{"a", "b", "c", "d", "e"}, 1, 2, "p", func(i int, s string) []*models.InlineKeyboardButton {
		if i != calls+2 {
			t.Fatal(i)
		}
		calls++
		return Row(Callback(s, s))
	})
	if err != nil || calls != 2 {
		t.Fatal(err, calls)
	}
	rows := p.InlineKeyboard
	if rows[0][0].Text != "c" || *rows[2][0].CallbackData != "p:0" || *rows[2][1].CallbackData != "p:2" {
		t.Fatal(rows)
	}
}
