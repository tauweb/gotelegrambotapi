package keyboard

import (
	"errors"
	"strconv"

	"github.com/tauweb/gotelegrambotapi/models"
)

// Paginator uses one-based pages. Total counts pages, or items if PageSize is positive.
// Window controls the number of consecutive page buttons (default 3).
type Paginator struct {
	Page, Total, PageSize, Window int
	Prefix, Previous, Next        string
}

func (p Paginator) Build() (*models.InlineKeyboardMarkup, error) {
	if p.PageSize < 0 || p.Total < 1 || p.Window < 0 || p.Window > 6 {
		return nil, errors.New("keyboard: invalid pagination settings")
	}
	if p.PageSize > 0 {
		p.Total = 1 + (p.Total-1)/p.PageSize
	}
	if p.Page < 1 || p.Page > p.Total {
		return nil, errors.New("keyboard: page out of range")
	}
	if p.Window == 0 {
		p.Window = 3
	}
	if p.Previous == "" {
		p.Previous = "◀"
	}
	if p.Next == "" {
		p.Next = "▶"
	}
	size := min(p.Window, p.Total)
	start := min(max(1, p.Page-size/2), p.Total-size+1)
	end := start + (size - 1)
	var buttons []*models.InlineKeyboardButton
	var err error
	add := func(label string, n int) {
		if err != nil {
			return
		}
		if label == "" {
			label = strconv.Itoa(n)
			if n == p.Page {
				label = "· " + label + " ·"
			}
		}
		var b *models.InlineKeyboardButton
		b, err = Action(label, p.Prefix).WithData(strconv.Itoa(n))
		buttons = append(buttons, b)
	}
	if p.Page > 1 {
		add(p.Previous, p.Page-1)
	}
	if start > 1 {
		add("", 1)
	}
	if start > 2 {
		add("…", start-1)
	}
	for i := 0; i < size; i++ {
		add("", start+i)
	}
	if end < p.Total-1 {
		add("…", end+1)
	}
	if end < p.Total {
		add("", p.Total)
	}
	if p.Page < p.Total {
		add(p.Next, p.Page+1)
	}
	if err != nil {
		return nil, err
	}
	if len(buttons) > 8 {
		return Inline(buttons[:len(buttons)/2], buttons[len(buttons)/2:]), nil
	}
	return Inline(buttons), nil
}
