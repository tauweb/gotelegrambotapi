// Command keyboards demonstrates keyboard construction and routing in private chats.
package main

import (
	"context"
	"log"
	"os"
	"time"

	tg "github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/bot"
	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/updates"
)

func main() {
	client, err := tg.New(tg.Config{Token: os.Getenv("BOT_TOKEN"), HTTPTimeout: 45 * time.Second, PollTimeout: 15 * time.Second})
	if err != nil {
		log.Fatal(err)
	}
	if err = configure(client).Start(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func configure(client *tg.Client) *bot.App {
	app := bot.New(client)
	app.PollOptions.AllowedUpdates = updates.Allow(updates.Message, updates.CallbackQuery)
	// A handler can still call Alert or Answer. AutoRespond acknowledges other clicks.
	app.Use(bot.Recover, bot.AutoRespond())
	private := app.Group(bot.Authorize(bot.InChat(models.ChatTypePrivate)))
	private.Command("start", help)
	private.Command("help", help)
	registerInline(private)
	registerReply(private)
	registerBuilder(private)
	registerDynamic(private)
	registerCallbacks(private)
	registerStyles(private)
	registerPagination(private)
	registerSpecial(private)
	registerNavigation(private)
	private.OnUnknownCommand(help)
	private.OnCallback(expired)
	return app
}

func help(c *bot.Context) error {
	return c.SendText("Keyboard demos\n/inline /reply /builder\n/dynamic /grid /callbacks\n/styles /pagination /special\n/navigation /remove")
}
func expired(c *bot.Context) error { return c.Alert("This button is no longer available. Try /start.") }

// Pressing the current page or revisiting a view can produce an unchanged edit.
func render(c *bot.Context, title string, kb *models.InlineKeyboardMarkup) error {
	err := c.EditOrSend(bot.Message(title).Keyboard(kb))
	if tg.IsMessageNotModified(err) {
		return nil
	}
	return err
}
