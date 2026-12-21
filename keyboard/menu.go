package keyboard

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/tauweb/gotelegrambotapi/models"
)

type MenuBuilder struct {
	rows [][]ButtonAction
	err  error
}

func NewMenu() *MenuBuilder                       { return &MenuBuilder{} }
func Line(buttons ...ButtonAction) []ButtonAction { return buttons }
func (b *MenuBuilder) Row(buttons ...ButtonAction) *MenuBuilder {
	b.rows = append(b.rows, slices.Clone(buttons))
	return b
}

// Split preserves order and leaves the final row short when necessary.
func Split[T any](width int, buttons []T) ([][]T, error) {
	if width < 1 {
		return nil, errors.New("keyboard: width must be positive")
	}
	var rows [][]T
	for row := range slices.Chunk(buttons, width) {
		rows = append(rows, slices.Clone(row))
	}
	return rows, nil
}
func (b *MenuBuilder) Grid(width int, buttons ...ButtonAction) *MenuBuilder {
	rows, err := Split(width, buttons)
	if err != nil {
		b.err = err
		return b
	}
	b.rows = append(b.rows, rows...)
	return b
}
func Grid(width int, buttons ...ButtonAction) (*models.InlineKeyboardMarkup, error) {
	return NewMenu().Grid(width, buttons...).Build()
}
func (b *MenuBuilder) Build() (*models.InlineKeyboardMarkup, error) {
	if b.err != nil {
		return nil, b.err
	}
	return Menu(b.rows...)
}
func Menu(rows ...[]ButtonAction) (*models.InlineKeyboardMarkup, error) {
	var kb models.InlineKeyboardMarkup
	for i, row := range rows {
		if len(row) == 0 {
			return nil, fmt.Errorf("keyboard: empty row %d", i+1)
		}
		var out []*models.InlineKeyboardButton
		for j, a := range row {
			button, err := a.WithData()
			if err != nil {
				return nil, fmt.Errorf("row %d column %d: %w", i+1, j+1, err)
			}
			out = append(out, button)
		}
		kb.InlineKeyboard = append(kb.InlineKeyboard, out)
	}
	if len(rows) == 0 {
		return nil, errors.New("keyboard: empty menu")
	}
	return &kb, nil
}

// ValidateInline also checks keyboards assembled with the low-level helpers.
func ValidateInline(k *models.InlineKeyboardMarkup) error {
	if k == nil {
		return errors.New("keyboard: missing markup")
	}
	for i, row := range k.InlineKeyboard {
		if len(row) == 0 {
			return fmt.Errorf("keyboard: empty row %d", i+1)
		}
		for j, b := range row {
			if err := validateButton(b); err != nil {
				return fmt.Errorf("row %d column %d: %w", i+1, j+1, err)
			}
		}
	}
	return nil
}
func (b *InlineBuilder) BuildChecked() (*models.InlineKeyboardMarkup, error) {
	k := b.Build()
	if err := ValidateInline(k); err != nil {
		return nil, err
	}
	return k, nil
}

// ValidateReply checks that each button has a label and at most one special action.
func ValidateReply(k *models.ReplyKeyboardMarkup) error {
	if k == nil || len(k.Keyboard) == 0 {
		return errors.New("keyboard: missing reply keyboard")
	}
	for i, row := range k.Keyboard {
		if len(row) == 0 {
			return fmt.Errorf("keyboard: empty row %d", i+1)
		}
		for j, b := range row {
			if b == nil || strings.TrimSpace(b.Text) == "" || !utf8.ValidString(b.Text) {
				return fmt.Errorf("keyboard: row %d column %d: invalid label", i+1, j+1)
			}
			count := 0
			for _, present := range []bool{b.RequestUsers != nil, b.RequestChat != nil, b.RequestManagedBot != nil, b.RequestContact != nil, b.RequestLocation != nil, b.RequestPoll != nil, b.WebApp != nil} {
				if present {
					count++
				}
			}
			if count > 1 {
				return fmt.Errorf("keyboard: row %d column %d: conflicting actions", i+1, j+1)
			}
		}
	}
	return nil
}
func (b *ReplyBuilder) BuildChecked() (*models.ReplyKeyboardMarkup, error) {
	k := b.Build()
	if err := ValidateReply(k); err != nil {
		return nil, err
	}
	return k, nil
}
