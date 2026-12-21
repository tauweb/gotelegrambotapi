package main

import (
	"github.com/tauweb/gotelegrambotapi/bot"
	"github.com/tauweb/gotelegrambotapi/keyboard"
)

var color = keyboard.Action("Color", "color")

func styles(c *bot.Context) error {
	// Modifiers return copies, so all three buttons share the same handler.
	kb, err := keyboard.Menu(keyboard.Line(
		color.Text("Primary").Primary().Data("primary"),
		color.Text("Success").Success().Data("success"),
		color.Text("Danger").Danger().Data("danger"),
	))
	if err != nil {
		return err
	}
	return render(c, "Button styles", kb)
}

func registerStyles(g *bot.RouteGroup) {
	g.Command("styles", styles)
	g.Button(color, func(c *bot.Context) error {
		switch c.Payload() {
		case "primary", "success", "danger":
			return c.Answer(c.Payload())
		}
		return expired(c)
	})
}
