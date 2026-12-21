package patterns_test

import (
	"context"
	"testing"
	"time"

	"github.com/tauweb/gotelegrambotapi/bot"
	"github.com/tauweb/gotelegrambotapi/models"
)

func TestAlbumLifecycle(t *testing.T) {
	var groups []bot.IncomingAlbum
	collector, err := bot.NewAlbumCollector(bot.AlbumsOptions{Timeout: time.Minute, OnAlbum: func(a bot.IncomingAlbum) error {
		groups = append(groups, a)
		return nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	// Receive out-of-order photos and one repeated delivery.
	for _, id := range []int64{12, 11, 12} {
		m := &models.Message{Chat: &models.Chat{ID: 7}, MediaGroupID: models.Ptr("weekend"), MessageID: id}
		if id == 12 {
			m.Caption = models.Ptr("Weekend")
		}
		collector.Add(m)
	}
	// Stop accepting updates before flushing outstanding groups.
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := collector.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	if len(groups) != 1 || groups[0].Caption() != "Weekend" || len(groups[0].Messages()) != 2 || groups[0].Messages()[0].MessageID != 11 {
		t.Fatal(groups)
	}
	album := bot.Album().Photo("first-file-id", bot.Message(groups[0].Caption())).Photo("second-file-id", nil)
	p, err := album.Build(models.NumericChatID(7))
	if err != nil || len(p.Media) != 2 {
		t.Fatal(err)
	}
}
