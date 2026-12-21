package bot

import (
	"testing"

	"github.com/tauweb/gotelegrambotapi/models"
)

func TestLanguage(t *testing.T) {
	u := &models.Update{Message: &models.Message{From: &models.User{LanguageCode: models.Ptr("es-ES")}}}
	c := &Context{Update: u}
	if c.LanguageCode() != "es-ES" {
		t.Fatal(c.LanguageCode())
	}
	u.CallbackQuery = &models.CallbackQuery{From: &models.User{LanguageCode: models.Ptr("es")}}
	if c.LanguageCode() != "es" {
		t.Fatal(c.LanguageCode())
	}
	u.CallbackQuery.From.LanguageCode = nil
	if c.LanguageCode() != "" {
		t.Fatal("unexpected fallback to original message")
	}
}
