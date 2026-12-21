// Command guide is a private-chat demo. It does not charge users or sync command menus.
package main

import (
	"context"
	"log"
	"os"
	"time"
	"unicode/utf8"

	tg "github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/bot"
	"github.com/tauweb/gotelegrambotapi/i18n"
	"github.com/tauweb/gotelegrambotapi/keyboard"
	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/updates"
)

func main() {
	client, err := tg.New(tg.Config{Token: os.Getenv("BOT_TOKEN"), HTTPTimeout: 45 * time.Second, PollTimeout: 15 * time.Second})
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
		"en": {"welcome": "Hello, {{.}}! Try /menu, /shop, /register, /report or /help.", "expired": "Use /shop to refresh."},
		"es": {"welcome": "¡Hola, {{.}}! Prueba /menu, /shop, /register, /report o /help.", "expired": "Abre /shop de nuevo."},
	})
	if err != nil {
		return nil, err
	}
	app := bot.New(client)
	app.AskTimeout = 2 * time.Minute
	app.PollOptions.AllowedUpdates = updates.Allow(updates.Message, updates.CallbackQuery, updates.InlineQuery)
	app.Use(bot.Recover, bot.Deduplicate(5*time.Minute), i18n.Auto(catalog), bot.AutoRespond())
	app.OnStart(func(context.Context) error { log.Print("Starting the guide"); return nil })
	app.OnShutdown(func(context.Context) error { log.Print("Guide stopped"); return nil })
	app.OnError(func(c *bot.Context, err error) { log.Printf("Update %d failed (%T)", c.Update.UpdateID, err) })

	private := app.Group(bot.Authorize(bot.InChat(models.ChatTypePrivate)))
	private.Command("start", func(c *bot.Context) error { return c.ReplyT("welcome", c.Sender().FullName()) }).Description("Open the guide")
	private.Command("help", func(c *bot.Context) error {
		return c.SendText("/menu · /hide · /shop · /register · /cancel · /report")
	})
	private.Command("menu", func(c *bot.Context) error {
		kb, err := keyboard.NewReply().Text("Catalog").Text("Help").Row().Text("Hide").Resize().Placeholder("Choose an action").BuildChecked()
		if err != nil {
			return err
		}
		return c.Send(bot.Message("Main menu").ReplyKeyboard(kb))
	})
	hide := func(c *bot.Context) error { return c.RemoveReplyKeyboard("Menu hidden") }
	private.Command("hide", hide)
	private.ReplyButton(keyboard.Text("Hide"), hide)
	private.ReplyButton(keyboard.Text("Help"), func(c *bot.Context) error { return app.Trigger("help", c) })
	private.ReplyButton(keyboard.Text("Catalog"), shop)
	private.Command("shop", shop).Description("Browse the catalog")
	private.Callback("page", shop)
	private.Button(details, showDetails)
	private.OnCallback(func(c *bot.Context) error { return c.AlertT("expired") })
	private.Command("register", register)
	private.Command("report", func(c *bot.Context) error {
		return c.SendDocumentBytes([]byte("product,stock\nTea,7\nCoffee,2\n"), "stock.csv")
	})
	private.OnPhoto(func(c *bot.Context) error { return c.Reply("Photo received. No download needed.") })
	private.OnDocument(func(c *bot.Context) error { return c.ReplyHTMLf("Received <b>%s</b>", c.Message().Document.FileID) })
	private.OnUnknownCommand(func(c *bot.Context) error { return app.Trigger("help", c) })
	private.OnText(func(c *bot.Context) error {
		if utf8.RuneCountInString(c.Text()) > 1500 {
			return c.Reply("Try a shorter message.")
		}
		return c.ReplyMarkdownV2f("You wrote *%s*", c.Text())
	})

	// Inline queries have a sender but no current chat. Return only public content.
	app.OnInlineQuery(func(c *bot.Context) error {
		return c.AnswerInline(models.NewInlineQueryResult(&models.InlineQueryResultArticle{
			ID: "catalog", Title: "Share catalog", InputMessageContent: models.NewInputMessageContent(&models.InputTextMessageContent{MessageText: "Catalog: Tea, Coffee, Cocoa"}),
		}))
	})
	return app, nil
}

func register(c *bot.Context) error {
	return c.Ask("Your name? Use /cancel to stop.", func(answer *bot.Context) error {
		name := answer.Text()
		if utf8.RuneCountInString(name) > 100 {
			return answer.Reply("Name too long. Try /register again.")
		}
		return answer.Ask("Your city?", func(city *bot.Context) error {
			if utf8.RuneCountInString(city.Text()) > 100 {
				return city.Reply("City too long. Try /register again.")
			}
			return city.ReplyHTMLf("Name: <b>%s</b>\nCity: %s", name, city.Text())
		})
	})
}
