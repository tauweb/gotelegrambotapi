package gotelegrambotapi

import (
	"context"
	"errors"

	"github.com/tauweb/gotelegrambotapi/models"
)

// ErrCallbackMessageUnavailable means a callback has no accessible edit target.
var ErrCallbackMessageUnavailable = errors.New("telegrambotapi: callback has no accessible message or inline message ID")

// AnswerCallback acknowledges a button press. An empty text and false alert
// silently dismiss the spinner; nonempty text shows a notification, or a
// dialog when alert is true. Use AnswerCallbackQuery for URL or cache options.
func (c *Client) AnswerCallback(ctx context.Context, query *models.CallbackQuery, text string, alert bool) error {
	if query == nil || query.ID == "" {
		return errors.New("telegrambotapi: callback query ID is required")
	}
	params := &AnswerCallbackQueryParams{CallbackQueryID: query.ID}
	if text != "" {
		params.Text = &text
	}
	if alert {
		params.ShowAlert = &alert
	}
	ok, err := c.AnswerCallbackQuery(ctx, params)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("telegrambotapi: callback was not acknowledged")
	}
	return nil
}

// EditCallbackText replaces the callback's message text and optional keyboard.
// It does not answer the callback. Use EditMessageText for other edit options.
func (c *Client) EditCallbackText(ctx context.Context, query *models.CallbackQuery, text string,
	markup *models.InlineKeyboardMarkup,
) (models.MessageOrTrue, error) {
	params := &EditMessageTextParams{Text: &text, ReplyMarkup: markup}
	if err := params.TargetCallback(query); err != nil {
		return models.MessageOrTrue{}, err
	}
	return c.EditMessageText(ctx, params)
}

// TargetCallback sets the edit destination while preserving text and formatting.
func (params *EditMessageTextParams) TargetCallback(query *models.CallbackQuery) error {
	params.ChatID, params.MessageID, params.InlineMessageID, params.BusinessConnectionID = nil, nil, nil, nil
	switch {
	case query == nil:
		return ErrCallbackMessageUnavailable
	case query.InlineMessageID != nil && *query.InlineMessageID != "":
		params.InlineMessageID = query.InlineMessageID
	case query.Message != nil:
		msg, ok := query.Message.Variant().(*models.Message)
		if !ok || msg == nil || msg.Chat == nil || msg.Chat.ID == 0 || msg.MessageID <= 0 {
			return ErrCallbackMessageUnavailable
		}
		params.ChatID = models.Ptr(models.NumericChatID(msg.Chat.ID))
		params.MessageID = &msg.MessageID
		params.BusinessConnectionID = msg.BusinessConnectionID
	default:
		return ErrCallbackMessageUnavailable
	}
	return nil
}
