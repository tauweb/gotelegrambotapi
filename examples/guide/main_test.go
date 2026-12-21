package main

import (
	"github.com/tauweb/gotelegrambotapi/botmock"
	"github.com/tauweb/gotelegrambotapi/models"
	"testing"
)

func TestPrivateGuide(t *testing.T) {
	m := botmock.NewBot(t)
	m.Chat.Type = models.ChatTypePrivate
	m.User.LanguageCode = models.Ptr("es-MX")
	a, err := configure(m.Client)
	if err != nil {
		t.Fatal(err)
	}
	m.Bind(a.Handler())
	m.SendCommand("/start")
	m.ExpectReply("¡Hola, Test! Prueba /menu, /shop, /register, /report o /help.")
	m.SendCommand("/menu")
	m.ExpectText("Main menu")
	m.SendText("Catalog")
	m.ExpectText("Tea")
	m.Click("page:2")
	m.ExpectText("Coffee")
	m.ExpectAnswer("", false)
	m.Click("details:2")
	m.ExpectAnswer("Coffee is available", true)
	m.Click("page:0")
	m.ExpectAnswer("Abre /shop de nuevo.", true)
	m.Click("old")
	m.ExpectAnswer("Abre /shop de nuevo.", true)
	m.SendCommand("/register")
	m.ExpectText("Your name? Use /cancel to stop.")
	m.SendText("A & B")
	m.ExpectText("Your city?")
	m.SendText("Madrid")
	m.ExpectReply("Name: <b>A &amp; B</b>\nCity: Madrid")
	m.SendText("Hide")
	m.ExpectText("Menu hidden")
}
