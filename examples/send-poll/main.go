// Command send-poll posts an anonymous poll to a chat.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/poll"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: send-poll CHAT_ID")
	}
	id, err := strconv.ParseInt(os.Args[1], 10, 64)
	if err != nil {
		log.Fatalf("invalid numeric chat ID: %v", err)
	}
	client, err := gotelegrambotapi.New(gotelegrambotapi.Config{Token: os.Getenv("BOT_TOKEN")})
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	params, err := poll.New("Which example should we try next?", "Inline buttons", "Media albums").
		Anonymous(true).Build(models.NumericChatID(id))
	if err != nil {
		log.Fatal(err)
	}
	msg, err := client.SendPoll(ctx, params)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Poll message ID:", msg.MessageID)
}
