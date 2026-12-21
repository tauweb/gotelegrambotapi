package main

import (
	"github.com/tauweb/gotelegrambotapi/bot"
	"github.com/tauweb/gotelegrambotapi/keyboard"
)

var closeButton = keyboard.Action("Close", "close")

func registerReply(g *bot.RouteGroup) {
	// The same text can be typed manually. Only use it for public actions.
	colors, hide := keyboard.Text("Colors"), keyboard.Text("Hide")
	g.Command("reply", func(c *bot.Context) error {
		kb, err := keyboard.NewReply().Button(colors).Button(hide).Resize().Persistent().Placeholder("Choose a demo").BuildChecked()
		if err != nil {
			return err
		}
		return c.Send(bot.Message("Reply buttons").ReplyKeyboard(kb))
	})
	g.ReplyButton(colors, styles)
	g.ReplyButton(hide, removeReply)
	g.Command("remove", removeReply)
	// Inline markup belongs to one message. Removing a reply keyboard requires a new message.
	g.Button(closeButton, func(c *bot.Context) error { return c.RemoveInlineKeyboard() })
}
func removeReply(c *bot.Context) error { return c.RemoveReplyKeyboard("Reply keyboard removed") }
