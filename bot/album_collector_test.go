package bot

import (
	"context"
	"errors"
	"github.com/tauweb/gotelegrambotapi/models"
	"testing"
	"time"
)

func TestCollectorTimerAndShutdown(t *testing.T) {
	got := make(chan IncomingAlbum, 3)
	failed := errors.New("callback")
	c, err := NewAlbumCollector(AlbumsOptions{Timeout: 30 * time.Millisecond, OnAlbum: func(a IncomingAlbum) error { got <- a; return failed }})
	if err != nil {
		t.Fatal(err)
	}
	msg := func(id int64) *models.Message {
		return &models.Message{Chat: &models.Chat{ID: 1}, MediaGroupID: models.Ptr("g"), MessageID: id}
	}
	m := msg(2)
	m.Caption = models.Ptr("ok")
	c.Add(m)
	c.Add(msg(1))
	c.Add(m)
	select {
	case a := <-got:
		if a.ID != "g" || len(a.Messages()) != 2 || a.Messages()[0].MessageID != 1 || a.Caption() != "ok" {
			t.Fatal(a)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timer")
	}
	c.Add(msg(3))
	for range 2 {
		if !errors.Is(c.Shutdown(context.Background()), failed) {
			t.Fatal("missing callback error")
		}
	}
	if c.Add(m) || len(got) != 1 {
		t.Fatal("final drain")
	}
}
