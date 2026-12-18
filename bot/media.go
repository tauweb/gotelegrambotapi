package bot

import (
	"errors"

	"github.com/tauweb/gotelegrambotapi"
)

func (c *Context) mediaParams(ref string, caption *MessageBuilder) (*gotelegrambotapi.SendMessageParams, error) {
	if ref == "" {
		return nil, errors.New("bot: missing media reference")
	}
	if caption == nil {
		caption = Message("")
	}
	return c.messageParams(caption)
}

// SendPhoto accepts a file ID, URL or attach:// reference and an optional caption (nil for none).
func (c *Context) SendPhoto(ref string, caption *MessageBuilder, files ...gotelegrambotapi.Attachment) error {
	p, err := c.mediaParams(ref, caption)
	if err != nil {
		return err
	}
	params := &gotelegrambotapi.SendPhotoParams{
		Photo: &ref, ChatID: p.ChatID, MessageThreadID: p.MessageThreadID,
		DirectMessagesTopicID: p.DirectMessagesTopicID, BusinessConnectionID: p.BusinessConnectionID,
		CaptionEntities: p.Entities, ReplyMarkup: p.ReplyMarkup,
		DisableNotification: p.DisableNotification, ProtectContent: p.ProtectContent,
		ReplyParameters: p.ReplyParameters,
	}
	if p.Text != "" {
		params.Caption = &p.Text
	}
	_, err = c.Client.SendPhoto(c.Context, params, files...)
	return err
}

// SendVideo accepts a file ID, URL or attach:// reference and an optional caption (nil for none).
func (c *Context) SendVideo(ref string, caption *MessageBuilder, files ...gotelegrambotapi.Attachment) error {
	p, err := c.mediaParams(ref, caption)
	if err != nil {
		return err
	}
	params := &gotelegrambotapi.SendVideoParams{
		Video: &ref, ChatID: p.ChatID, MessageThreadID: p.MessageThreadID,
		DirectMessagesTopicID: p.DirectMessagesTopicID, BusinessConnectionID: p.BusinessConnectionID,
		CaptionEntities: p.Entities, ReplyMarkup: p.ReplyMarkup,
		DisableNotification: p.DisableNotification, ProtectContent: p.ProtectContent,
		ReplyParameters: p.ReplyParameters,
	}
	if p.Text != "" {
		params.Caption = &p.Text
	}
	_, err = c.Client.SendVideo(c.Context, params, files...)
	return err
}

// SendDocument accepts a file ID, URL or attach:// reference and an optional caption (nil for none).
func (c *Context) SendDocument(ref string, caption *MessageBuilder, files ...gotelegrambotapi.Attachment) error {
	p, err := c.mediaParams(ref, caption)
	if err != nil {
		return err
	}
	params := &gotelegrambotapi.SendDocumentParams{
		Document: &ref, ChatID: p.ChatID, MessageThreadID: p.MessageThreadID,
		DirectMessagesTopicID: p.DirectMessagesTopicID, BusinessConnectionID: p.BusinessConnectionID,
		CaptionEntities: p.Entities, ReplyMarkup: p.ReplyMarkup,
		DisableNotification: p.DisableNotification, ProtectContent: p.ProtectContent,
		ReplyParameters: p.ReplyParameters,
	}
	if p.Text != "" {
		params.Caption = &p.Text
	}
	_, err = c.Client.SendDocument(c.Context, params, files...)
	return err
}
