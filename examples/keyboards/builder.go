package main

import (
	"github.com/tauweb/gotelegrambotapi/bot"
	"github.com/tauweb/gotelegrambotapi/keyboard"
)

func registerBuilder(g *bot.RouteGroup) {
	g.Command("builder", func(c *bot.Context) error {
		// Use the inline builder to mix callback, URL and client-side copy buttons.
		kb, err := keyboard.NewInline().
			Callback("Show code", "code").CopyText("Copy code", "DEMO-42").Row().
			URL("SDK source", "https://github.com/tauweb/gotelegrambotapi").BuildChecked()
		if err != nil {
			return err
		}
		return render(c, "Mixed keyboard", kb)
	})
	g.Callback("code", func(c *bot.Context) error { return c.Alert("DEMO-42") })
}
