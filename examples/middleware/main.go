// Command middleware restricts a group of routes to a configured Telegram user ID.
package main

import (
	"context"
	"log"
	"os"
	"strconv"
	"time"

	tg "github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/bot"
	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/updates"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: middleware OWNER_ID")
	}
	owner, err := strconv.ParseInt(os.Args[1], 10, 64)
	if err != nil || owner <= 0 {
		log.Fatal("expected a positive user ID")
	}
	client, err := tg.New(tg.Config{Token: os.Getenv("BOT_TOKEN")})
	if err != nil {
		log.Fatal(err)
	}
	app, err := configure(client, owner)
	if err != nil {
		log.Fatal(err)
	}
	if err = app.Start(context.Background()); err != nil {
		log.Fatal(err)
	}
}

var actor = bot.NewKey[int64]()

// Put only the verified update sender into the next handler's context.
func identify(next updates.Handler) updates.Handler {
	return func(ctx context.Context, u *models.Update) error {
		if u.Message == nil || u.Message.From == nil || u.Message.SenderChat != nil {
			return nil
		}
		return next(actor.With(ctx, u.Message.From.ID), u)
	}
}

func configure(client *tg.Client, owner int64) (*bot.App, error) {
	app := bot.New(client)
	// Outermost middleware runs first. Deduplication shares successful deliveries.
	app.Use(bot.Recover, bot.Deduplicate(time.Minute), identify)
	private := app.Group(bot.Authorize(bot.InChat(models.ChatTypePrivate)))
	private.Command("start", func(c *bot.Context) error { return c.Reply("Try /whoami and /panel") })
	private.Command("whoami", func(c *bot.Context) error {
		id, ok := actor.Get(c)
		if !ok {
			return nil
		}
		return c.Reply(strconv.FormatInt(id, 10))
	})
	// Unauthorized requests stop here. A hidden command alone does not restrict access.
	admin := private.Group(bot.Authorize(bot.FromUser(owner)))
	denied := bot.Bind(client, func(c *bot.Context) error { return c.Reply("Please wait") })
	throttle, err := bot.AntiFlood(1, 10*time.Second, denied)
	if err != nil {
		return nil, err
	}
	admin.Command("panel", func(c *bot.Context) error { return c.Reply("Owner panel") }, throttle)
	return app, nil
}
