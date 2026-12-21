package main

import (
	"fmt"

	"github.com/tauweb/gotelegrambotapi/bot"
	"github.com/tauweb/gotelegrambotapi/keyboard"
)

func registerCallbacks(g *bot.RouteGroup) {
	quantity := keyboard.Action("Two teas", "quantity")
	tag := keyboard.Action("Show tag", "tag")
	g.Command("callbacks", func(c *bot.Context) error {
		kb, err := keyboard.Menu(keyboard.Line(quantity.Data("101", "2"), tag.DataEncoded("drink:tea")))
		if err != nil {
			return err
		}
		return render(c, "Choose a payload", kb)
	})
	// For quantity:101:2, Action returns quantity and Payload returns 101:2.
	g.Button(quantity, func(c *bot.Context) error {
		id, idErr := c.ArgInt64(0)
		n, nErr := c.ArgInt(1)
		if len(c.Args()) != 2 || idErr != nil || nErr != nil || id != 101 || n < 1 || n > 10 {
			return expired(c)
		}
		return c.Alert(fmt.Sprintf("Tea × %d", n))
	})
	// Encoding preserves delimiters. It does not authenticate the value.
	g.Button(tag, func(c *bot.Context) error {
		value, err := c.ArgDecoded(0)
		if err != nil || len(c.Args()) != 1 || value != "drink:tea" {
			return expired(c)
		}
		return c.Answer(value)
	})
}
