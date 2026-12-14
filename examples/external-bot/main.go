// Command external-bot demonstrates using the SDK from a separate Go module.
package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/bot"
	"github.com/tauweb/gotelegrambotapi/keyboard"
	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/updates"
)

func main() {
	client, err := gotelegrambotapi.New(gotelegrambotapi.Config{Token: os.Getenv("BOT_TOKEN")})
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	const callback = "welcome:hello"
	colors := map[string]string{
		"red":   "Red",
		"blue":  "Blue",
		"green": "Green",
	}
	router, err := bot.NewRouter(
		bot.Route{
			Match: bot.All(bot.InChat(models.ChatTypePrivate), bot.Command("start", "")),
			Handle: func(ctx context.Context, update *models.Update) error {
				markup := models.NewReplyMarkup(keyboard.Inline(
					keyboard.Row(keyboard.Callback("Say hello", callback)),
				))
				_, err := client.SendMessage(ctx, &gotelegrambotapi.SendMessageParams{
					ChatID:      models.Ptr(models.NumericChatID(update.Message.Chat.ID)),
					Text:        "Welcome!",
					ReplyMarkup: &markup,
				})
				return err
			},
		},
		bot.Route{
			Match: bot.CallbackData(callback),
			Handle: func(ctx context.Context, update *models.Update) error {
				return client.AnswerCallback(ctx, update.CallbackQuery, "Hello!", true)
			},
		},
		bot.Route{
			Match: bot.Command("colors", ""),
			Handle: func(ctx context.Context, update *models.Update) error {
				red := keyboard.Callback(colors["red"], "colors:red")
				red.Style = models.Ptr(models.ButtonStyleDanger)
				blue := keyboard.Callback(colors["blue"], "colors:blue")
				blue.Style = models.Ptr(models.ButtonStylePrimary)
				green := keyboard.Callback(colors["green"], "colors:green")
				green.Style = models.Ptr(models.ButtonStyleSuccess)
				markup := models.NewReplyMarkup(keyboard.Inline(keyboard.Row(red, blue, green)))
				_, err := client.SendMessage(ctx, &gotelegrambotapi.SendMessageParams{
					ChatID:      models.Ptr(models.NumericChatID(update.Message.Chat.ID)),
					Text:        "Choose a color:",
					ReplyMarkup: &markup,
				})
				return err
			},
		},
		bot.Route{
			Match: bot.CallbackPrefix("colors"),
			Handle: func(ctx context.Context, update *models.Update) error {
				query := update.CallbackQuery
				args, ok := bot.CallbackArgs(query, "colors")
				if ok && len(args) == 1 {
					if color, exists := colors[args[0]]; exists {
						return client.AnswerCallback(ctx, query, "Selected: "+color, false)
					}
				}
				return client.AnswerCallback(ctx, query, "Unknown color.", false)
			},
		},
	)
	if err != nil {
		log.Fatal(err)
	}
	_, err = updates.Poll(ctx, client, 0, updates.PollOptions{
		AllowedUpdates: updates.Allow(updates.Message, updates.CallbackQuery),
	}, router.Handle)
	if err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal(err)
	}
}
