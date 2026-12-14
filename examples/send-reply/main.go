// Command send-reply echoes incoming text to the same chat.
package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"

	"github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/updates"
)

func main() {
	client, err := gotelegrambotapi.New(gotelegrambotapi.Config{Token: os.Getenv("BOT_TOKEN")})
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	handle := func(ctx context.Context, update *models.Update) error {
		msg := update.Message
		if msg == nil || msg.Chat == nil || msg.Text == nil ||
			(msg.From != nil && msg.From.IsBot) {
			return nil
		}
		_, err := client.ReplyText(ctx, msg, "You wrote: "+*msg.Text)
		return err
	}
	_, err = updates.Poll(ctx, client, 0, updates.PollOptions{
		AllowedUpdates: updates.Allow(updates.Message),
	}, handle)
	if err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal(err)
	}
}
