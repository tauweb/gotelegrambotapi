package main

import (
	"testing"

	"github.com/tauweb/gotelegrambotapi/botmock"
	"github.com/tauweb/gotelegrambotapi/models"
)

func TestFormats(t *testing.T) {
	m := botmock.NewBot(t)
	m.User.FirstName = "A&B_1"
	m.Chat.Type = models.ChatTypePrivate
	m.Bind(configure(m.Client).Handler())
	m.SendCommand("html")
	m.ExpectReply("Hello, <b>A&amp;B_1</b>")
	m.SendCommand("markdown")
	m.ExpectReply("Hello, *A&B\\_1*")
	m.SendCommand("card")
	m.ExpectText("Hello, A&B_1\nStatus NEW\nRead the docs")
	m.Click("read")
	m.ExpectText("Status READ")
	m.ExpectAnswer("Updated", false)
}
