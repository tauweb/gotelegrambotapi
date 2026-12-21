package main

import (
	"github.com/tauweb/gotelegrambotapi/bot"
	"github.com/tauweb/gotelegrambotapi/keyboard"
)

type product struct {
	id   int64
	name string
}

var products = []product{{101, "Tea"}, {102, "Coffee"}, {105, "Cocoa"}, {110, "Juice"}, {112, "Water"}}
var pick = keyboard.Action("Choose", "pick")

// Carry stable IDs so reordering the catalog cannot change a button's meaning.
func choices(items []product) []keyboard.ButtonAction {
	buttons := make([]keyboard.ButtonAction, 0, len(items))
	for _, p := range items {
		buttons = append(buttons, pick.Text(p.name).DataInt64(p.id))
	}
	return buttons
}

func registerDynamic(g *bot.RouteGroup) {
	g.Command("dynamic", func(c *bot.Context) error {
		rows, err := keyboard.Split(1, choices(products))
		if err != nil {
			return err
		}
		kb, err := keyboard.Menu(rows...)
		if err != nil {
			return err
		}
		return render(c, "One item per row", kb)
	})
	g.Command("grid", func(c *bot.Context) error {
		kb, err := keyboard.NewMenu().Grid(2, choices(products)...).Row(closeButton).Build()
		if err != nil {
			return err
		}
		return render(c, "Two items per row", kb)
	})
	g.Button(pick, func(c *bot.Context) error {
		id, err := c.ArgInt64(0)
		if err != nil || len(c.Args()) != 1 {
			return expired(c)
		}
		for _, p := range products {
			if p.id == id {
				return c.Answer("Selected " + p.name)
			}
		}
		return expired(c)
	})
}
