// Command messages demonstrates formatting and editing in a private chat.
package main

import (
	"context"
	"log"
	"os"

	tg "github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/bot"
	"github.com/tauweb/gotelegrambotapi/keyboard"
	"github.com/tauweb/gotelegrambotapi/models"
)

func main() {
	client, err := tg.New(tg.Config{Token: os.Getenv("BOT_TOKEN")})
	if err != nil {
		log.Fatal(err)
	}
	if err = configure(client).Start(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func configure(client *tg.Client) *bot.App {
	a := bot.New(client)
	a.Use(bot.Recover, bot.AutoRespond())
	g := a.Group(bot.Authorize(bot.InChat(models.ChatTypePrivate)))
	g.Command("start", func(c *bot.Context) error { return c.Reply("Try /card, /html, /markdown, /prompt or /file") })
	g.Command("card", func(c *bot.Context) error {
		kb, err := keyboard.NewInline().Callback("Mark as read", "read").BuildChecked()
		if err != nil {
			return err
		}
		// Entity builders accept raw text and maintain UTF-16 offsets for you.
		msg := bot.Message("Hello, ").Bold(c.Sender().FullName()).NewLine().
			Italic("Status").Text(" ").Code("NEW").NewLine().
			Link("Read the docs", "https://github.com/tauweb/gotelegrambotapi").NoPreview().Silent().Keyboard(kb)
		return c.Send(msg)
	})
	g.Callback("read", func(c *bot.Context) error {
		if err := c.EditMessage(bot.Message("Status ").Code("READ")); err != nil && !tg.IsMessageNotModified(err) {
			return err
		}
		return c.Answer("Updated")
	})
	// Keep the markup constant and interpolate untrusted names only as text.
	g.Command("html", func(c *bot.Context) error { return c.ReplyHTMLf("Hello, <b>%s</b>", c.Sender().FullName()) })
	g.Command("markdown", func(c *bot.Context) error { return c.ReplyMarkdownV2f("Hello, *%s*", c.Sender().FullName()) })
	g.Command("prompt", func(c *bot.Context) error { return c.ForceReply("Reply to this message") })
	g.OnReply(func(c *bot.Context) error { return c.Reply("Reply received") })
	g.Command("file", func(c *bot.Context) error { return c.SendDocumentBytes([]byte("Hello!\n"), "hello.txt") })
	return a
}
