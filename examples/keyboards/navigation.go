package main

import (
	"github.com/tauweb/gotelegrambotapi/bot"
	"github.com/tauweb/gotelegrambotapi/keyboard"
)

func registerNavigation(g *bot.RouteGroup) {
	g.Command("navigation", navigate)
	g.Callback("nav", navigate)
}

func navigate(c *bot.Context) error {
	// Encode the destination, so Back works even after restarting the bot.
	dest := func(label, id string) keyboard.ButtonAction { return keyboard.Action(label, "nav").Data(id) }
	view := "home"
	if c.Callback() != nil {
		view = c.Payload()
	}
	var title string
	var buttons []keyboard.ButtonAction
	switch view {
	case "home":
		title = "Main menu"
		buttons = keyboard.Line(dest("Settings", "settings"), closeButton)
	case "settings":
		title = "Settings"
		buttons = keyboard.Line(dest("About", "about"), dest("Back", "home"))
	case "about":
		title = "Keyboard demo"
		buttons = keyboard.Line(dest("Back", "settings"), dest("Home", "home"))
	default:
		return expired(c)
	}
	kb, err := keyboard.Menu(buttons)
	if err != nil {
		return err
	}
	return render(c, title, kb)
}
