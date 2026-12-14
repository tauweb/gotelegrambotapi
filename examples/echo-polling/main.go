// Echo-polling replies to text messages received through long polling.
package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/internal/exampleecho"
	"github.com/tauweb/gotelegrambotapi/updates"
)

func main() {
	client, err := gotelegrambotapi.New(gotelegrambotapi.Config{Token: os.Getenv("BOT_TOKEN")})
	if err != nil {
		log.Fatal(err)
	}
	handler, err := exampleecho.Handler(client)
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := checkBot(ctx, client); err != nil {
		log.Fatal(err)
	}
	// This minimal example does not persist its offset across runs.
	log.Print("polling for messages and callback queries")
	offset, err := updates.Poll(ctx, client, 0, updates.PollOptions{
		AllowedUpdates: updates.Allow(updates.Message, updates.CallbackQuery),
	}, handler)
	if err != nil && !errors.Is(err, context.Canceled) {
		log.Fatalf("poll stopped at offset %d: %v", offset, err)
	}
}

func checkBot(ctx context.Context, client *gotelegrambotapi.Client) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	me, err := client.GetMe(ctx)
	if err != nil {
		return err
	}
	if me == nil {
		return errors.New("getMe returned no bot identity")
	}
	if me.Username != nil {
		log.Printf("connected to @%s", *me.Username)
	} else {
		log.Printf("connected to bot %d", me.ID)
	}
	info, err := client.GetWebhookInfo(ctx)
	if err != nil {
		return err
	}
	if info == nil {
		return errors.New("getWebhookInfo returned no delivery status")
	}
	if info.URL != "" {
		return errors.New("webhook is active; remove it from this test bot before starting polling")
	}
	return nil
}
