package main

import (
	"github.com/tauweb/gotelegrambotapi/bot"
	"github.com/tauweb/gotelegrambotapi/keyboard"
)

// Replace the placeholder URL with your own HTTPS Mini App before deployment.
const demoURL = "https://example.org/"

func registerSpecial(g *bot.RouteGroup) {
	g.Command("special", func(c *bot.Context) error {
		// Telegram accepts only one kind of markup per message.
		links, err := keyboard.NewInline().URL("Website", demoURL).WebApp("Web App", demoURL).BuildChecked()
		if err != nil {
			return err
		}
		requests, err := keyboard.NewReply().RequestContact("Share contact").RequestLocation("Share location").
			Row().Text("Hide").Resize().OneTime().BuildChecked()
		if err != nil {
			return err
		}
		if err = c.Send(bot.Message("Example links").Keyboard(links)); err != nil {
			return err
		}
		return c.Send(bot.Message("Sharing is optional. Use Hide to dismiss.").ReplyKeyboard(requests))
	})
	// Structured messages can also arrive independently of the keyboard.
	// Avoid logging, storing or echoing personal data in this demo.
	g.OnContact(func(c *bot.Context) error { return c.Reply("Contact received") })
	g.OnLocation(func(c *bot.Context) error { return c.Reply("Location received") })
}
