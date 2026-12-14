package bot

import (
	"context"
	"errors"
	"testing"

	"github.com/tauweb/gotelegrambotapi/models"
)

func TestRouterFirstMatchAndFallback(t *testing.T) {
	want := errors.New("handler failed")
	calls := 0
	routes := []Route{
		{Match: func(u *models.Update) bool { return u.Message != nil }, Handle: func(context.Context, *models.Update) error {
			return want
		}},
		{Handle: func(context.Context, *models.Update) error {
			calls++
			return nil
		}},
	}
	router, err := NewRouter(routes...)
	if err != nil {
		t.Fatal(err)
	}
	routes[0] = Route{}
	ctx := context.Background()
	if err := router.Handle(ctx, &models.Update{Message: &models.Message{}}); err != want || calls != 0 {
		t.Fatalf("first match: error=%v fallback calls=%d", err, calls)
	}
	if err := router.Handle(ctx, &models.Update{}); err != nil || calls != 1 {
		t.Fatalf("fallback: error=%v calls=%d", err, calls)
	}
}

func TestRouterRejectsInvalidRoutes(t *testing.T) {
	if _, err := NewRouter(Route{}); err == nil {
		t.Fatal("expected an error for a missing handler")
	}
	fallback := Route{Handle: func(context.Context, *models.Update) error { return nil }}
	if _, err := NewRouter(fallback, fallback); err == nil {
		t.Fatal("expected an error for a fallback before the last route")
	}
}
