package bot

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/updates"
)

func TestChainOrder(t *testing.T) {
	var calls []string
	wrap := func(name string) Middleware {
		return func(next updates.Handler) updates.Handler {
			return func(ctx context.Context, update *models.Update) error {
				calls = append(calls, name+" in")
				err := next(ctx, update)
				calls = append(calls, name+" out")
				return err
			}
		}
	}
	wantErr := errors.New("handler failed")
	handler := Chain(func(context.Context, *models.Update) error {
		calls = append(calls, "handler")
		return wantErr
	}, wrap("outer"), wrap("inner"))

	err := handler(context.Background(), &models.Update{})
	want := []string{"outer in", "inner in", "handler", "inner out", "outer out"}
	if err != wantErr || !slices.Equal(calls, want) {
		t.Fatalf("calls=%v, error=%v; want %v, %v", calls, err, want, wantErr)
	}
}

func TestChainShortCircuit(t *testing.T) {
	handler := Chain(func(context.Context, *models.Update) error {
		t.Fatal("blocked update reached the handler")
		return nil
	}, func(updates.Handler) updates.Handler {
		return func(context.Context, *models.Update) error { return nil }
	})
	if err := handler(context.Background(), &models.Update{}); err != nil {
		t.Fatal(err)
	}
}
