// Command send-album sends a local JPEG and an existing Telegram photo as one album.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/models"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(args []string) error {
	if len(args) != 3 {
		return errors.New("usage: send-album CHAT_ID LOCAL_JPEG TELEGRAM_PHOTO_FILE_ID")
	}
	chatID, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		return fmt.Errorf("parse numeric chat ID: %w", err)
	}
	client, err := gotelegrambotapi.New(gotelegrambotapi.Config{Token: os.Getenv("BOT_TOKEN")})
	if err != nil {
		return err
	}
	file, err := os.Open(args[1])
	if err != nil {
		return err
	}
	defer file.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	messages, err := client.SendMediaGroup(ctx, &gotelegrambotapi.SendMediaGroupParams{
		ChatID: models.NumericChatID(chatID),
		Media: []models.MediaGroupItem{
			models.NewMediaGroupItem(&models.InputMediaPhoto{Media: "attach://local_photo"}),
			models.NewMediaGroupItem(&models.InputMediaPhoto{Media: args[2]}),
		},
	}, gotelegrambotapi.Attachment{
		// The name must match the attach:// reference, not the filename.
		Name: "local_photo",
		File: gotelegrambotapi.Upload{
			Filename:    filepath.Base(args[1]),
			ContentType: "image/jpeg",
			Reader:      file,
		},
	})
	if err != nil {
		return err
	}
	for _, msg := range messages {
		fmt.Printf("Sent message %d\n", msg.MessageID)
	}
	return nil
}
