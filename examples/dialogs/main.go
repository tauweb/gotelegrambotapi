// Command dialogs keeps only the pending step and a short answer in memory.
package main

import (
	"context"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	tg "github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/bot"
	"github.com/tauweb/gotelegrambotapi/i18n"
	"github.com/tauweb/gotelegrambotapi/models"
)

func main() {
	client, err := tg.New(tg.Config{Token: os.Getenv("BOT_TOKEN")})
	if err != nil {
		log.Fatal(err)
	}
	app, err := configure(client)
	if err != nil {
		log.Fatal(err)
	}
	if err = app.Start(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func configure(client *tg.Client) (*bot.App, error) {
	catalog, err := i18n.New("en", i18n.Messages{
		"en": {"intro": "Try /plan or /cancel.", "name": "Project name?", "days": "How many days (1–30)?", "summary": "{{.Name}} · {{.Days}} days"},
		"es": {"intro": "Prueba /plan o /cancel.", "name": "¿Nombre del proyecto?", "days": "¿Cuántos días (1–30)?", "summary": "{{.Name}} · {{.Days}} días"},
	})
	if err != nil {
		return nil, err
	}
	app := bot.New(client)
	app.AskTimeout = 2 * time.Minute
	app.Use(bot.Recover, i18n.Auto(catalog))
	g := app.Group(bot.Authorize(bot.InChat(models.ChatTypePrivate)))
	intro := func(c *bot.Context) error { return c.SendT("intro") }
	g.Command("start", intro)
	g.Command("plan", askName)
	g.OnText(intro)
	return app, nil
}

func askName(c *bot.Context) error {
	prompt, err := c.T("name")
	if err != nil {
		return err
	}
	return c.Ask(prompt, func(reply *bot.Context) error {
		name := strings.TrimSpace(reply.Text())
		if name == "" || utf8.RuneCountInString(name) > 80 {
			return askName(reply)
		}
		// Capture the validated answer, never the old request context.
		return askDays(reply, name)
	})
}

func askDays(c *bot.Context, name string) error {
	prompt, err := c.T("days")
	if err != nil {
		return err
	}
	return c.Ask(prompt, func(reply *bot.Context) error {
		days, err := strconv.Atoi(strings.TrimSpace(reply.Text()))
		if err != nil || days < 1 || days > 30 {
			return askDays(reply, name)
		}
		return reply.ReplyT("summary", map[string]any{"Name": name, "Days": days})
	})
}
