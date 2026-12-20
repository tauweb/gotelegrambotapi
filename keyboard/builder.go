package keyboard

import "github.com/tauweb/gotelegrambotapi/models"

// InlineBuilder collects inline buttons from left to right.
type InlineBuilder struct {
	rows [][]*models.InlineKeyboardButton
}

func NewInline() *InlineBuilder { return &InlineBuilder{} }

func (b *InlineBuilder) Button(button *models.InlineKeyboardButton) *InlineBuilder {
	if button != nil {
		b.rows = appendButton(b.rows, button)
	}
	return b
}
func (b *InlineBuilder) Callback(label, data string) *InlineBuilder {
	return b.Button(Callback(label, data))
}
func (b *InlineBuilder) URL(label, url string) *InlineBuilder { return b.Button(URL(label, url)) }

// WebApp adds a private-chat Mini App button with an HTTPS URL.
func (b *InlineBuilder) WebApp(label, url string) *InlineBuilder {
	return b.Button(WebApp(label, url))
}

func (b *InlineBuilder) Row() *InlineBuilder                 { b.rows = append(b.rows, nil); return b }
func (b *InlineBuilder) Build() *models.InlineKeyboardMarkup { return Inline(b.rows...) }

// ReplyBuilder collects custom reply buttons.
type ReplyBuilder struct {
	rows         [][]*models.KeyboardButton
	resize, once bool
}

func NewReply() *ReplyBuilder { return &ReplyBuilder{} }
func (b *ReplyBuilder) Button(button *models.KeyboardButton) *ReplyBuilder {
	if button != nil {
		b.rows = appendButton(b.rows, button)
	}
	return b
}
func (b *ReplyBuilder) Text(label string) *ReplyBuilder { return b.Button(Text(label)) }

// RequestContact adds a private-chat button for sharing the user's phone number.
func (b *ReplyBuilder) RequestContact(label string) *ReplyBuilder {
	return b.Button(RequestContact(label))
}

func (b *ReplyBuilder) Row() *ReplyBuilder     { b.rows = append(b.rows, nil); return b }
func (b *ReplyBuilder) Resize() *ReplyBuilder  { b.resize = true; return b }
func (b *ReplyBuilder) OneTime() *ReplyBuilder { b.once = true; return b }
func (b *ReplyBuilder) Build() *models.ReplyKeyboardMarkup {
	m := Reply(b.rows...)
	if b.resize {
		m.ResizeKeyboard = models.Ptr(true)
	}
	if b.once {
		m.OneTimeKeyboard = models.Ptr(true)
	}
	return m
}

func appendButton[T any](rows [][]T, button T) [][]T {
	if len(rows) == 0 {
		rows = append(rows, nil)
	}
	i := len(rows) - 1
	rows[i] = append(rows[i], button)
	return rows
}
