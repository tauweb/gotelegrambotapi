package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/updates"
)

type pollingClient func(*gotelegrambotapi.GetUpdatesParams) ([]*models.Update, error)

func (c pollingClient) GetUpdates(_ context.Context, params *gotelegrambotapi.GetUpdatesParams) ([]*models.Update, error) {
	return c(params)
}

func TestPollingCursorResumesFromFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cursor.json")
	for _, first := range []int64{0, 42} {
		cursor, err := loadCursor(path)
		if err != nil || cursor.NextOffset != first {
			t.Fatalf("load cursor: %+v, %v; want offset %d", cursor, err, first)
		}
		ctx, cancel := context.WithCancel(context.Background())
		client := pollingClient(func(params *gotelegrambotapi.GetUpdatesParams) ([]*models.Update, error) {
			if *params.Offset != first {
				t.Fatalf("getUpdates offset = %d, want %d", *params.Offset, first)
			}
			return []*models.Update{{UpdateID: 41}, {UpdateID: 42}}, nil
		})
		wantID := int64(41)
		if first != 0 {
			wantID = 42
		}
		next, err := updates.PollFromCursor(ctx, client, cursor, updates.PollOptions{}, func(_ context.Context, u *models.Update) error {
			if u.UpdateID != wantID {
				t.Fatalf("handled update %d, want %d", u.UpdateID, wantID)
			}
			return nil
		}, func(_ context.Context, next updates.PollCursor) error {
			defer cancel()
			return saveCursor(path, next)
		})
		cancel()
		if !errors.Is(err, context.Canceled) || next.NextOffset != wantID+1 {
			t.Fatalf("poll stopped at %+v: %v", next, err)
		}
		got, err := loadCursor(path)
		if err != nil || got.NextOffset != next.NextOffset || !got.LastHandledAt.Equal(next.LastHandledAt) {
			t.Fatalf("saved cursor = %+v (%v), want %+v", got, err, next)
		}
	}
}

func TestLoadCursorRejectsDamagedCheckpoint(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cursor.json")
	for _, data := range []string{"{", "null", "{}", `{"next_offset":15}`} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := loadCursor(path); err == nil {
			t.Fatalf("unexpected success for %q", data)
		}
	}
}

func TestSaveCursorFailedRenameCleansTemporaryFile(t *testing.T) {
	path := t.TempDir()
	target := filepath.Join(path, "target")
	if err := os.Mkdir(target, 0700); err != nil {
		t.Fatal(err)
	}
	if err := saveCursor(target, updates.PollCursor{NextOffset: 42, LastHandledAt: time.Now()}); err == nil {
		t.Fatal("expected rename over a directory to fail")
	}
	entries, err := os.ReadDir(path)
	if err != nil || len(entries) != 1 || entries[0].Name() != "target" {
		t.Fatalf("unexpected directory state: %v (%v)", entries, err)
	}
}
