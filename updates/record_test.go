package updates

import (
	"bytes"
	"context"
	"errors"
	"github.com/tauweb/gotelegrambotapi/models"
	"strings"
	"testing"
)

func TestReplay(t *testing.T) {
	var b bytes.Buffer
	ctx := context.Background()
	raw := "{\"update_id\":2,\"future\":true}\n{\"update_id\":1}\n"
	if err := Replay(ctx, strings.NewReader(raw), 0, Record(&b, nil)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "future") {
		t.Fatal(b.String())
	}
	stop := errors.New("stop")
	h := func(_ context.Context, u *models.Update) error {
		if u.UpdateID != 2 {
			t.Fatal(u.UpdateID)
		}
		return stop
	}
	if err := Replay(ctx, &b, 0, h); !errors.Is(err, stop) {
		t.Fatal(err)
	}
	for _, s := range []string{"{}", raw} {
		if err := Replay(ctx, strings.NewReader(s), 10, h); err == nil || errors.Is(err, stop) {
			t.Fatal(err)
		}
	}
}
