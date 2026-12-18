package bot

import (
	"errors"
	"unicode/utf8"

	"github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/models"
)

// StarsInvoiceBuilder describes a one-time Telegram Stars invoice.
type StarsInvoiceBuilder struct {
	title, description, payload string
	amount                      int64
	silent                      bool
}

// StarsInvoice takes a product title, an opaque order payload and a whole number of Stars.
// Set Description before building or sending the invoice.
func StarsInvoice(title, payload string, amount int64) *StarsInvoiceBuilder {
	return &StarsInvoiceBuilder{title: title, payload: payload, amount: amount}
}

func (b *StarsInvoiceBuilder) Description(text string) *StarsInvoiceBuilder {
	b.description = text
	return b
}

func (b *StarsInvoiceBuilder) Silent() *StarsInvoiceBuilder {
	b.silent = true
	return b
}

// Build validates the invoice and returns a fresh XTR request.
func (b *StarsInvoiceBuilder) Build(chat models.ChatID) (*gotelegrambotapi.SendInvoiceParams, error) {
	switch {
	case b == nil:
		return nil, errors.New("bot: missing Stars invoice")
	case b.amount <= 0:
		return nil, errors.New("bot: Stars amount must be positive")
	case !utf8.ValidString(b.title) || b.title == "" || utf8.RuneCountInString(b.title) > 32:
		return nil, errors.New("bot: invoice title requires 1-32 UTF-8 characters")
	case !utf8.ValidString(b.description) || b.description == "" || utf8.RuneCountInString(b.description) > 255:
		return nil, errors.New("bot: invoice description requires 1-255 UTF-8 characters")
	case !utf8.ValidString(b.payload) || len(b.payload) == 0 || len(b.payload) > 128:
		return nil, errors.New("bot: invoice payload requires 1-128 bytes of valid UTF-8")
	}
	p := &gotelegrambotapi.SendInvoiceParams{
		ChatID: chat, Title: b.title, Description: b.description, Payload: b.payload,
		ProviderToken: models.Ptr(""), Currency: "XTR",
		Prices: []*models.LabeledPrice{{Label: b.title, Amount: b.amount}},
	}
	if b.silent {
		p.DisableNotification = models.Ptr(true)
	}
	return p, nil
}

// SendInvoice sends a Stars invoice in the current topic. It does not confirm payment.
func (c *Context) SendInvoice(b *StarsInvoiceBuilder) error {
	target, err := c.messageParams(Message(""))
	if err != nil {
		return err
	}
	p, err := b.Build(*target.ChatID)
	if err != nil {
		return err
	}
	p.MessageThreadID = target.MessageThreadID
	p.DirectMessagesTopicID = target.DirectMessagesTopicID
	_, err = c.Client.SendInvoice(c.Context, p)
	return err
}
