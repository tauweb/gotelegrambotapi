package main

import (
	"testing"

	"github.com/tauweb/gotelegrambotapi/botmock"
	"github.com/tauweb/gotelegrambotapi/models"
)

func TestPlan(t *testing.T) {
	m := botmock.NewBot(t)
	m.Chat.Type = models.ChatTypePrivate
	m.User.LanguageCode = models.Ptr("es-MX")
	a, err := configure(m.Client)
	if err != nil {
		t.Fatal(err)
	}
	m.Bind(a.Handler())
	m.SendCommand("plan")
	m.ExpectText("¿Nombre del proyecto?")
	m.SendText("Demo")
	m.ExpectText("¿Cuántos días (1–30)?")
	m.SendText("0")
	m.ExpectText("¿Cuántos días (1–30)?")
	m.SendText("5")
	m.ExpectReply("Demo · 5 días")
	m.SendCommand("plan")
	m.SendCommand("cancel")
	m.SendText("5")
	m.ExpectText("Prueba /plan o /cancel.")
}
