package updates_test

import (
	"context"
	"net/http"

	"github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/updates"
)

func ExamplePoll() {
	run := func(ctx context.Context, bot *gotelegrambotapi.Client, nextOffset int64) (int64, error) {
		return updates.Poll(ctx, bot, nextOffset, updates.PollOptions{
			AllowedUpdates: models.Ptr([]string{"message"}),
		}, func(ctx context.Context, update *models.Update) error {
			msg := update.Message
			if msg == nil || msg.Chat == nil || msg.Text == nil {
				return nil
			}
			_, err := bot.SendMessage(ctx, &gotelegrambotapi.SendMessageParams{
				ChatID: models.Ptr(models.NumericChatID(msg.Chat.ID)),
				Text:   *msg.Text,
			})
			return err
		})
	}
	_ = run
}

func ExampleWebhook() {
	mount := func(mux *http.ServeMux, secret string, handle updates.Handler) error {
		webhook, err := updates.Webhook(updates.WebhookOptions{SecretToken: secret}, handle)
		if err != nil {
			return err
		}
		mux.Handle("/telegram", webhook)
		return nil
	}
	_ = mount
}
