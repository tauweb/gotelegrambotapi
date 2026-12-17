package gotelegrambotapi

import (
	"context"
	"github.com/tauweb/gotelegrambotapi/models"
)

func (c *Client) EditText(ctx context.Context, chat models.ChatID, id int64, text string) (models.MessageOrTrue, error) {
	return c.EditMessageText(ctx, &EditMessageTextParams{ChatID: &chat, MessageID: &id, Text: &text})
}
func (c *Client) Delete(ctx context.Context, chat models.ChatID, id int64) error {
	_, err := c.DeleteMessage(ctx, &DeleteMessageParams{ChatID: chat, MessageID: id})
	return err
}
func (c *Client) SendPhotoUpload(ctx context.Context, chat models.ChatID, file Upload) (*models.Message, error) {
	return c.SendPhoto(ctx, &SendPhotoParams{ChatID: &chat}, Attachment{Name: "photo", File: file})
}
func (c *Client) SendDocumentUpload(ctx context.Context, chat models.ChatID, file Upload) (*models.Message, error) {
	return c.SendDocument(ctx, &SendDocumentParams{ChatID: &chat}, Attachment{Name: "document", File: file})
}
func (c *Client) AnswerCallbackText(ctx context.Context, q *models.CallbackQuery, text string) error {
	return c.AnswerCallback(ctx, q, text, false)
}
