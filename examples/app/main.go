// Command app demonstrates sharing a menu between a command and a button.
package main

import (
	"context"
	"log"
	"os"
	"time"

	tg "github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/bot"
	"github.com/tauweb/gotelegrambotapi/keyboard"
)

func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	client, err := tg.New(tg.Config{
		Token:       os.Getenv("TELEGRAM_BOT_TOKEN"),
		HTTPTimeout: 45 * time.Second,
		PollTimeout: 10 * time.Second,
	})
	if err != nil {
		return err
	}

	app := bot.New(client)
	app.Use(bot.Recover, bot.AutoRespond())
	page := keyboard.Action("Next", "page")
	menu := func(c *bot.Context) error {
		kb, err := keyboard.Menu(keyboard.Line(page.Primary().DataInt64(2)))
		if err != nil {
			return err
		}
		return c.EditOrSend(bot.Message("Page one").Keyboard(kb))
	}
	app.Command("start", menu).Description("Open menu")
	app.Callback("back", menu)
	app.Button(page, func(c *bot.Context) error {
		n, err := c.ArgInt64(0)
		if err != nil || n != 2 || len(c.Args()) != 1 {
			return c.Alert("Unknown page")
		}
		back := keyboard.Callback("Back", "back")
		return c.EditMessage(bot.Message("Page two").Keyboard(keyboard.Inline(keyboard.Row(back))))
	})
	app.OnCallback(func(c *bot.Context) error { return c.Alert("Menu expired. Try /start") })
	app.OnUnknownCommand(func(c *bot.Context) error { return c.Reply("Try /start") })
	return app.Start(ctx)
}
