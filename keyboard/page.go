package keyboard

import (
	"errors"
	"strconv"
	"unicode/utf8"

	"github.com/tauweb/gotelegrambotapi/models"
)

// Page selects zero-based rows in groups of size and appends navigation
// callbacks in prefix:index format.
func Page(rows [][]*models.InlineKeyboardButton, index, size int, prefix string) (*models.InlineKeyboardMarkup, error) {
	return Paginate(rows, index, size, prefix, func(_ int, row []*models.InlineKeyboardButton) []*models.InlineKeyboardButton { return row })
}

// Paginate renders one row per visible item. The renderer receives the
// absolute zero-based item index. Navigation uses prefix:page callbacks.
func Paginate[T any](items []T, index, size int, prefix string, render func(int, T) []*models.InlineKeyboardButton) (*models.InlineKeyboardMarkup, error) {
	if len(items) == 0 || size < 1 || index < 0 || index > (len(items)-1)/size || prefix == "" || !utf8.ValidString(prefix) || render == nil {
		return nil, errors.New("keyboard: invalid page")
	}
	start := index * size
	end := start + min(size, len(items)-start)
	page := make([][]*models.InlineKeyboardButton, 0, end-start)
	var nav []*models.InlineKeyboardButton
	for _, i := range []int{index - 1, index + 1} {
		if i < 0 || i > (len(items)-1)/size {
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
	for i := start; i < end; i++ {
		page = append(page, render(i, items[i]))
	}
	if len(nav) > 0 {
		page = append(page, nav)
	}
	return Inline(page...), nil
}
