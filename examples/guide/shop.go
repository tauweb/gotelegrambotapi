package main

import (
	tg "github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/bot"
	"github.com/tauweb/gotelegrambotapi/keyboard"
)

var products = []string{"Tea", "Coffee", "Cocoa"}
var details = keyboard.Action("Details", "details")

func shop(c *bot.Context) error {
	page := 1
	if c.Callback() != nil {
		n, err := c.ArgInt(0)
		if err != nil || len(c.Args()) != 1 || n < 1 || n > len(products) {
			return c.AlertT("expired")
		}
		page = n
	}
	nav, err := (keyboard.Paginator{Page: page, Total: len(products), Prefix: "page"}).Build()
	if err != nil {
		return err
	}
	kb, err := keyboard.Menu(keyboard.Line(details.Text("About " + products[page-1]).Primary().DataInt64(int64(page))))
	if err != nil {
		return err
	}
	kb.InlineKeyboard = append(kb.InlineKeyboard, nav.InlineKeyboard...)
	err = c.EditOrSend(bot.Message(products[page-1]).Keyboard(kb))
	if tg.IsMessageNotModified(err) {
		return nil
	}
	return err
}
func showDetails(c *bot.Context) error {
	n, err := c.ArgInt(0)
	if err != nil || len(c.Args()) != 1 || n < 1 || n > len(products) {
		return c.AlertT("expired")
	}
	return c.Alert(products[n-1] + " is available")
}
