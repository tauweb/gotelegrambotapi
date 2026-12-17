package bot

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tauweb/gotelegrambotapi/models"
)

func TestReceipts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "receipts.json")
	mw, err := FileDeduplicate(path, 1, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	fn := func(context.Context, *models.Update) error { calls.Add(1); return nil }
	h := mw(fn)
	ctx := context.Background()
	u := &models.Update{UpdateID: 7}
	var wg sync.WaitGroup
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := h(ctx, u); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if _, err := FileDeduplicate(path, 2, time.Hour); err == nil {
		t.Fatal("bot mismatch")
	}
	again, err := FileDeduplicate(path, 1, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if err := again(fn)(ctx, u); err != nil || calls.Load() != 1 {
		t.Fatal(err, calls.Load())
	}
}

func TestReceiptRetry(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "receipt")
	mw, err := FileDeduplicate(path, 1, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	u := &models.Update{UpdateID: 3}
	stop := errors.New("handler failed")
	if err := mw(func(context.Context, *models.Update) error { return stop })(ctx, u); err != stop {
		t.Fatal(err)
	}
	if err := os.Rename(path, path+".old"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	calls := 0
	h := mw(func(context.Context, *models.Update) error { calls++; return nil })
	if h(ctx, u) == nil {
		t.Fatal("missing write failure")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := h(ctx, u); err != nil || calls != 2 {
		t.Fatal(err, calls)
	}
}
