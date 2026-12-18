package bot

import (
	"errors"
	"strings"
	"unicode/utf8"

	api "github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/models"
)

// ReplyKeyboard sets a custom reply keyboard for a new message.
func (b *MessageBuilder) ReplyKeyboard(k *models.ReplyKeyboardMarkup) *MessageBuilder {
	if k == nil {
		b.markup = nil
	} else {
		b.markup = models.Ptr(models.NewReplyMarkup(k))
	}
	return b
}

// BuildEdit builds a single text edit for a chat message.
func (b *MessageBuilder) BuildEdit(chat models.ChatID, id int64) (*api.EditMessageTextParams, error) {
	if id <= 0 {
		return nil, errors.New("bot: invalid message ID")
	}
	p, err := b.editParams()
	if err != nil {
		return nil, err
	}
	p.ChatID = &chat
	p.MessageID = &id
	return p, nil
}

func (b *MessageBuilder) editParams() (*api.EditMessageTextParams, error) {
	if b == nil || b.silent || b.protect || b.replyTo != nil {
		return nil, errors.New("bot: edit requires a message without delivery options")
	}
	text, entities := b.body.Build()
	if strings.TrimSpace(text) == "" || !utf8.ValidString(text) || utf8.RuneCountInString(text) > messageLimit {
		return nil, errors.New("bot: edit requires 1-4096 characters")
	}
	p := &api.EditMessageTextParams{Text: &text}
	if len(entities) > 0 {
		p.Entities = &entities
	}
	if b.noPreview {
		p.LinkPreviewOptions = &models.LinkPreviewOptions{IsDisabled: models.Ptr(true)}
	}
	if b.markup != nil {
		k, ok := b.markup.Variant().(*models.InlineKeyboardMarkup)
		if !ok {
			return nil, errors.New("bot: edits support only inline keyboards")
		}
		p.ReplyMarkup = k
	}
	return p, nil
}

// EditMessage edits the current callback target, including inline messages.
func (c *Context) EditMessage(b *MessageBuilder) error {
	if c.Update == nil {
		return api.ErrCallbackMessageUnavailable
	}
	p, err := b.editParams()
	if err != nil {
		return err
	}
	err = p.TargetCallback(c.Update.CallbackQuery)
	if err != nil {
		return err
	}
	_, err = c.Client.EditMessageText(c.Context, p)
	return err
}
