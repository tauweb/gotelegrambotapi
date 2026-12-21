package main

import (
	"github.com/tauweb/gotelegrambotapi/bot"
	"github.com/tauweb/gotelegrambotapi/keyboard"
)

func registerInline(g *bot.RouteGroup) {
	// The label can change without changing the routing ID.
	hello := keyboard.Action("Say hello", "hello")
	g.Command("inline", func(c *bot.Context) error {
		kb, err := keyboard.Menu(keyboard.Line(hello, closeButton))
		if err != nil {
			return err
		}
		return render(c, "Inline buttons", kb)
	})
	g.Button(hello, func(c *bot.Context) error { return c.Answer("Hello!") })
}
