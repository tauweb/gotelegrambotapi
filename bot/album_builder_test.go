package bot

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/tauweb/gotelegrambotapi/botmock"
	"github.com/tauweb/gotelegrambotapi/models"
)

func TestAlbumValidation(t *testing.T) {
	chat := models.NumericChatID(1)
	for _, a := range []*AlbumBuilder{nil, Album(), Album().Photo("a", nil), Album().Audio("a", nil).Video("b", nil), Album().Photo("a", nil).Document("b", nil), Album().Photo("", nil).Photo("b", nil), Album().LivePhoto("v", "", nil).Photo("a", nil), Album().Video("a", Message("x").Silent()).Video("b", nil)} {
		if _, err := a.Build(chat); err == nil {
			t.Fatalf("accepted invalid album %+v", a)
		}
	}
	for _, a := range []*AlbumBuilder{Album().Audio("a", nil).Audio("b", nil), Album().Document("a", nil).Document("b", nil)} {
		if _, err := a.Build(chat); err != nil {
			t.Fatal(err)
		}
	}
	a := Album()
	for i := 0; i < 10; i++ {
		a.Photo("id", nil)
	}
	if _, err := a.Build(chat); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Photo("extra", nil).Build(chat); err == nil {
		t.Fatal("accepted 11 items")
	}
}

func TestSendAlbum(t *testing.T) {
	calls := 0
	client, err := botmock.New(func(method string, r *http.Request) (int, string) {
		calls++
		var p struct {
			Chat    int64                  `json:"chat_id"`
			Thread  int64                  `json:"message_thread_id"`
			Silent  bool                   `json:"disable_notification"`
			Protect bool                   `json:"protect_content"`
			Reply   models.ReplyParameters `json:"reply_parameters"`
			Media   []struct {
				Type, Media, Caption, Photo string
				Entities                    []models.MessageEntity `json:"caption_entities"`
			}
		}
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			t.Fatal(err)
		}
		if method != "sendMediaGroup" || p.Chat != 7 || p.Thread != 8 || !p.Silent || !p.Protect || p.Reply.MessageID == nil || *p.Reply.MessageID != 9 || len(p.Media) != 3 {
			t.Fatal(method, p)
		}
		m := p.Media
		if m[0].Type != "photo" || m[0].Caption != "👍ok" || len(m[0].Entities) != 1 || m[0].Entities[0].Offset != 2 || m[1].Type != "video" || m[1].Media != "v" || m[2].Type != "live_photo" || m[2].Photo != "cover" {
			t.Fatal(m)
		}
		return 200, `{"ok":true,"result":[]}`
	})
	if err != nil {
		t.Fatal(err)
	}
	c := &Context{context.Background(), client, &models.Update{Message: &models.Message{Chat: &models.Chat{ID: 7}, MessageThreadID: models.Ptr(int64(8))}}}
	a := Album().Photo("p", Message("👍").Bold("ok")).Video("v", nil).LivePhoto("mov", "cover", nil).Silent().Protect().ReplyTo(9)
	if err := c.SendAlbum(a); err != nil || calls != 1 {
		t.Fatal(err, calls)
	}
}
