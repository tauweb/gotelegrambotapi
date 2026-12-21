package keyboard

import (
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/tauweb/gotelegrambotapi/models"
)

// ButtonAction describes a reusable callback. All modifiers return copies.
type ButtonAction struct {
	label, id, payload, icon string
	style                    models.ButtonStyle
	invalid                  bool
}

func Action(label, id string) ButtonAction            { return ButtonAction{label: label, id: id} }
func (a ButtonAction) ID() string                     { return a.id }
func (a ButtonAction) Text(label string) ButtonAction { a.label = label; return a }
func (a ButtonAction) Icon(id string) ButtonAction    { a.icon = id; return a }
func (a ButtonAction) Success() ButtonAction          { a.style = models.ButtonStyleSuccess; return a }
func (a ButtonAction) Danger() ButtonAction           { a.style = models.ButtonStyleDanger; return a }
func (a ButtonAction) Primary() ButtonAction          { a.style = models.ButtonStylePrimary; return a }

// Data replaces positional arguments. Validation is deferred until menu construction.
func (a ButtonAction) Data(args ...string) ButtonAction {
	a.invalid = false
	for _, s := range args {
		if s == "" || strings.Contains(s, ":") {
			a.invalid = true
		}
	}
	a.payload = strings.Join(args, ":")
	return a
}
func (a ButtonAction) DataInt64(n int64) ButtonAction { return a.Data(strconv.FormatInt(n, 10)) }

// DataEncoded stores a nonempty argument containing arbitrary delimiters. Read with Context.ArgDecoded.
func (a ButtonAction) DataEncoded(s string) ButtonAction {
	return a.Data(base64.RawURLEncoding.EncodeToString([]byte(s)))
}

func (a ButtonAction) WithData(args ...string) (*models.InlineKeyboardButton, error) {
	if len(args) > 0 {
		a = a.Data(args...)
	}
	if strings.TrimSpace(a.id) == "" || strings.Contains(a.id, ":") || a.invalid {
		return nil, errors.New("keyboard: invalid action or argument")
	}
	data := a.id
	if a.payload != "" {
		data += ":" + a.payload
	}
	b := Callback(a.label, data)
	if a.icon != "" {
		b.IconCustomEmojiID = models.Ptr(a.icon)
	}
	if a.style != "" {
		b.Style = models.Ptr(a.style)
	}
	if err := validateButton(b); err != nil {
		return nil, err
	}
	return b, nil
}
func validateButton(b *models.InlineKeyboardButton) error {
	if b == nil || strings.TrimSpace(b.Text) == "" || !utf8.ValidString(b.Text) {
		return errors.New("keyboard: invalid label")
	}
	if d := b.CallbackData; d != nil && (len(*d) == 0 || len(*d) > 64 || !utf8.ValidString(*d)) {
		return errors.New("keyboard: callback must be 1–64 UTF-8 bytes")
	}
	count := 0
	for _, ok := range []bool{b.CallbackData != nil, b.URL != nil, b.WebApp != nil, b.LoginURL != nil, b.SwitchInlineQuery != nil, b.SwitchInlineQueryCurrentChat != nil, b.SwitchInlineQueryChosenChat != nil, b.CopyText != nil, b.CallbackGame != nil, b.Pay != nil, b.Disabled != nil} {
		if ok {
			count++
		}
	}
	if count != 1 {
		return errors.New("keyboard: expected exactly one button action")
	}
	return nil
}
