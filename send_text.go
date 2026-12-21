package gotelegrambotapi

import (
	"context"
	"errors"

	"github.com/tauweb/gotelegrambotapi/models"
)

// SendText sends text to a numeric chat ID or a chat username.
// Use SendMessage to set formatting, reply markup, or other message options.
func (c *Client) SendText(ctx context.Context, chatID models.ChatID, text string) (*models.Message, error) {
	return c.SendMessage(ctx, &SendMessageParams{ChatID: &chatID, Text: text})
}

// SendTyping shows a one-time typing indicator in the source message's chat and thread.
func (c *Client) SendTyping(ctx context.Context, msg *models.Message) error {
	if msg == nil || msg.Chat == nil || msg.Chat.ID == 0 {
		return errors.New("telegrambotapi: typing requires a chat")
	}
	_, err := c.SendChatAction(ctx, &SendChatActionParams{
		ChatID:               models.NumericChatID(msg.Chat.ID),
		MessageThreadID:      msg.MessageThreadID,
		BusinessConnectionID: msg.BusinessConnectionID,
		Action:               models.ChatActionTyping,
	})
	return err
}

// ReplyText sends text as a reply to an existing chat message.
// Use SendMessage for custom quotes, reply markup, or ephemeral replies.
func (c *Client) ReplyText(ctx context.Context, msg *models.Message, text string) (*models.Message, error) {
	params, err := ReplyTo(msg, text)
	if err != nil {
		return nil, err
	}
	return c.SendMessage(ctx, params)
}

// ReplyTo builds an editable reply preserving the source chat, topic and business connection.
func ReplyTo(msg *models.Message, text string) (*SendMessageParams, error) {
	if msg == nil || msg.Chat == nil || msg.Chat.ID == 0 || msg.MessageID <= 0 {
		return nil, errors.New("telegrambotapi: reply requires a chat and a valid message ID")
	}
	params := &SendMessageParams{
		ChatID:               models.NumericChatIDPtr(msg.Chat.ID),
		BusinessConnectionID: msg.BusinessConnectionID,
		Text:                 text,
		ReplyParameters:      &models.ReplyParameters{MessageID: models.Ptr(msg.MessageID)},
	}
	if msg.DirectMessagesTopic != nil {
		params.DirectMessagesTopicID = &msg.DirectMessagesTopic.TopicID
	} else {
		params.MessageThreadID = msg.MessageThreadID
	}
	return params, nil
}
