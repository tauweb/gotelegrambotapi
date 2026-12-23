package bot

import (
	"context"
	"errors"

	api "github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/models"
)

// MenuTarget addresses a chat menu. MessageID is the reply target for a new
// message (zero sends without a reply), or the existing menu for an edit.
type MenuTarget struct {
	ChatID    int64
	MessageID int
	Edit      bool
}

// MenuTransport preserves application-specific delivery queues and formatting.
type MenuTransport interface {
	SendMessageWithKeyboard(int64, int, string, *models.InlineKeyboardMarkup) error
	EditMenuMessageWithKeyboard(int64, int, string, *models.InlineKeyboardMarkup) error
}

// Deliver selects exactly one transport operation. Failed edits are never
// retried as new messages. The caller handles callback acknowledgement.
func (t MenuTarget) Deliver(client MenuTransport, text string, k *models.InlineKeyboardMarkup) error {
	if client == nil || !t.valid() {
		return errors.New("bot: invalid menu target or transport")
	}
	if t.Edit {
		return client.EditMenuMessageWithKeyboard(t.ChatID, t.MessageID, text, k)
	}
	return client.SendMessageWithKeyboard(t.ChatID, t.MessageID, text, k)
}

func (t MenuTarget) valid() bool {
	return t.ChatID != 0 && (t.MessageID > 0 || !t.Edit && t.MessageID == 0)
}

// Send uses the native client and builder for a menu at an explicit target.
// The target overrides any reply address on the builder.
func (t MenuTarget) Send(ctx context.Context, client *api.Client, b *MessageBuilder) error {
	if client == nil || b == nil || !t.valid() {
		return errors.New("bot: invalid menu target or message")
	}
	chat := models.NumericChatID(t.ChatID)
	if t.Edit {
		builder := *b
		builder.replyTo = nil
		p, err := builder.BuildEdit(chat, int64(t.MessageID))
		if err != nil {
			return err
		}
		_, err = client.EditMessageText(ctx, p)
		return err
	}
	p := b.Build(chat)
	p.ReplyParameters = nil
	if t.MessageID != 0 {
		p.ReplyParameters = &models.ReplyParameters{MessageID: models.Ptr(int64(t.MessageID))}
	}
	_, err := client.SendMessage(ctx, p)
	return err
}
