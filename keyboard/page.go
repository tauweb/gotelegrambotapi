package keyboard

import (
	"errors"
	"github.com/tauweb/gotelegrambotapi/models"
	"strconv"
	"unicode/utf8"
)

// Page selects zero-based rows in groups of size and appends navigation
// callbacks in prefix:index format.
func Page(rows [][]*models.InlineKeyboardButton, index, size int, prefix string) (*models.InlineKeyboardMarkup, error) {
	if len(rows) == 0 || size < 1 || index < 0 || index > (len(rows)-1)/size || prefix == "" || !utf8.ValidString(prefix) {
		return nil, errors.New("keyboard: invalid page")
	}
	start := index * size
	end := start + min(size, len(rows)-start)
	page := append([][]*models.InlineKeyboardButton(nil), rows[start:end]...)
	var nav []*models.InlineKeyboardButton
	for _, i := range []int{index - 1, index + 1} {
		if i < 0 || i > (len(rows)-1)/size {
			continue
		}
		label := "‹"
		if i > index {
			label = "›"
		}
		data := prefix + ":" + strconv.Itoa(i)
		if len(data) > 64 {
			return nil, errors.New("keyboard: callback exceeds 64 bytes")
		}
		nav = append(nav, Callback(label, data))
	}
	if len(nav) > 0 {
		page = append(page, nav)
	}
	return Inline(page...), nil
}
