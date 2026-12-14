// Command polling-cursor runs an echo bot with a persisted polling checkpoint.
package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/internal/exampleecho"
	"github.com/tauweb/gotelegrambotapi/updates"
)

func main() {
	path := os.Getenv("BOT_CURSOR_FILE")
	if path == "" {
		log.Fatal("set BOT_CURSOR_FILE to a checkpoint file dedicated to this bot")
	}
	cursor, err := loadCursor(path)
	if err != nil {
		log.Fatalf("load polling cursor: %v", err)
	}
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

	log.Printf("starting polling with saved offset %d", cursor.NextOffset)
	next, err := updates.PollFromCursor(ctx, client, cursor, updates.PollOptions{
		AllowedUpdates: updates.Allow(updates.Message, updates.CallbackQuery),
	}, handler, func(_ context.Context, next updates.PollCursor) error {
		return saveCursor(path, next)
	})
	if err != nil && !errors.Is(err, context.Canceled) {
		log.Fatalf("poll stopped at offset %d: %v", next.NextOffset, err)
	}
}
