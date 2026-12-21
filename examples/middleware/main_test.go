package main

import (
	"context"
	"net/http"
	"testing"

	"github.com/tauweb/gotelegrambotapi/botmock"
	"github.com/tauweb/gotelegrambotapi/models"
)

func TestMiddleware(t *testing.T) {
	m := botmock.NewBot(t)
	m.Chat.Type = models.ChatTypePrivate
	a, err := configure(m.Client, m.User.ID)
	if err != nil {
		t.Fatal(err)
	}
	m.Bind(a.Handler())
	m.SendCommand("whoami")
	m.ExpectReply("1")
	m.SendCommand("panel")
	m.ExpectReply("Owner panel")
	m.SendCommand("panel")
	m.ExpectReply("Please wait")
}
func TestDenied(t *testing.T) {
	client, err := botmock.New(func(string, *http.Request) (int, string) { t.Fatal("unexpected owner response"); return 0, "" })
	if err != nil {
		t.Fatal(err)
	}
	a, err := configure(client, 42)
	if err != nil {
		t.Fatal(err)
	}
	h, err := a.Handler()
	if err != nil {
		t.Fatal(err)
	}
	msg := &models.Message{From: &models.User{ID: 7}, Chat: &models.Chat{ID: 7, Type: models.ChatTypePrivate}, Text: models.Ptr("/panel"), Entities: &[]*models.MessageEntity{{Type: models.MessageEntityBotCommand, Length: 6}}}
	if err = h(context.Background(), &models.Update{UpdateID: 1, Message: msg}); err != nil {
		t.Fatal(err)
	}
}
