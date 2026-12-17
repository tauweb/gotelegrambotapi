package bot

import (
	"context"
	"github.com/tauweb/gotelegrambotapi/models"
	"testing"
)

func TestMenuRoutes(t *testing.T) {
	called := false
	cmd := CommandRoute{Name: "help", Description: "Помощь", Handle: func(context.Context, *models.Update) error { called = true; return nil }}
	routes, p, err := CommandMenu("demo", cmd)
	if err != nil || p.Commands[0].Command != "help" {
		t.Fatal(err)
	}
	r, err := NewRouter(routes...)
	if err != nil {
		t.Fatal(err)
	}
	u := &models.Update{Message: &models.Message{Text: models.Ptr("/help@demo"), Entities: &[]*models.MessageEntity{{Type: models.MessageEntityBotCommand, Length: 10}}}}
	if err = r.Handle(context.Background(), u); err != nil || !called {
		t.Fatal(err)
	}
	if _, _, err = CommandMenu("", cmd, cmd); err == nil {
		t.Fatal("duplicate")
	}
	cmd.Name = "/help"
	if _, _, err = CommandMenu("", cmd); err == nil {
		t.Fatal("slash")
	}
}
