package main

import (
	"fmt"

	"github.com/tauweb/gotelegrambotapi/bot"
	"github.com/tauweb/gotelegrambotapi/keyboard"
)

func registerPagination(g *bot.RouteGroup) {
	g.Command("pagination", page)
	g.Callback("page", page)
}

func page(c *bot.Context) error {
	const size = 2
	// Paginator uses one-based pages. Check the range before slicing products.
	n := 1
	pages := (len(products) + size - 1) / size
	if c.Callback() != nil {
		value, err := c.ArgInt(0)
		if err != nil || len(c.Args()) != 1 || value < 1 || value > pages {
			return expired(c)
		}
		n = value
	}
	first := (n - 1) * size
	kb, err := keyboard.Grid(size, choices(products[first:min(first+size, len(products))])...)
	if err != nil {
		return err
	}
	nav, err := (keyboard.Paginator{Page: n, Total: len(products), PageSize: size, Prefix: "page"}).Build()
	if err != nil {
		return err
	}
	kb.InlineKeyboard = append(kb.InlineKeyboard, nav.InlineKeyboard...)
	return render(c, fmt.Sprintf("Catalog %d/%d", n, pages), kb)
}
