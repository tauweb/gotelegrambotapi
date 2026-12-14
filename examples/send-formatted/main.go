// Command send-formatted sends formatted text without HTML or Markdown.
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
)

func main() {
	if len(os.Args) != 3 {
		log.Fatal("usage: send-formatted CHAT_ID NAME")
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

	var builder models.EntityBuilder
	text, entities := builder.Text("\U0001F44B Hello, ").Bold(os.Args[2]).Text("! ").Link("SDK docs", "https://github.com/tauweb/gotelegrambotapi").Build()
	msg, err := client.SendMessage(ctx, &gotelegrambotapi.SendMessageParams{
		ChatID:   models.Ptr(models.NumericChatID(id)),
		Text:     text,
		Entities: &entities,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Sent message ID:", msg.MessageID)
}
