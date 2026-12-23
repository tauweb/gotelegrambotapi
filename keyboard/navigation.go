package keyboard

import (
	"math"
	"strconv"

	"github.com/tauweb/gotelegrambotapi/models"
)

// Window exposes the first size items of a single query result. Fetch size+1
// rows to detect a next page without counting or loading the entire dataset.
func Window[T any](items []T, size int) ([]T, bool) {
	if size <= 0 {
		return nil, false
	}
	if len(items) <= size {
		return items, false
	}
	return items[:size], true
}

// Navigation builds a zero-based pager without requiring a total row count.
// Prefix is literal (include any separator). Data overrides Prefix for custom
// callback formats. As with Callback, the caller owns the callback byte limit.
type Navigation struct {
	Prefix         string
	Data           func(int) string
	Previous, Next string
	Center         *models.InlineKeyboardButton
}

// Row returns previous, optional center and next buttons, omitting unavailable directions.
// Page -1 denotes a view before the first page: next opens page zero.
func (n Navigation) Row(page int, hasNext bool) []*models.InlineKeyboardButton {
	if page < -1 {
		return nil
	}
	data := n.Data
	if data == nil {
		data = func(i int) string { return n.Prefix + strconv.Itoa(i) }
	}
	row := make([]*models.InlineKeyboardButton, 0, 3)
	if page > 0 {
		if n.Previous == "" {
			n.Previous = "‹"
		}
		row = append(row, Callback(n.Previous, data(page-1)))
	}
	if n.Center != nil {
		row = append(row, n.Center)
	}
	if hasNext && page < math.MaxInt {
		if n.Next == "" {
			n.Next = "›"
		}
		row = append(row, Callback(n.Next, data(page+1)))
	}
	return row
}
