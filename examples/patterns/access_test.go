package patterns_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/tauweb/gotelegrambotapi/bot"
	"github.com/tauweb/gotelegrambotapi/botmock"
	"github.com/tauweb/gotelegrambotapi/deeplink"
	"github.com/tauweb/gotelegrambotapi/keyboard"
	"github.com/tauweb/gotelegrambotapi/miniapp"
	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/updates"
)

// Every privileged action checks membership, even if an old button is still visible.
func TestAdminGroup(t *testing.T) {
	role := "member"
	client, err := botmock.New(func(method string, r *http.Request) (int, string) {
		if method != "getChatMember" {
			t.Fatal(method)
		}
		return 200, fmt.Sprintf(`{"ok":true,"result":{"status":%q,"user":{"id":42,"first_name":"Sam"},"can_delete_messages":true}}`, role)
	})
	if err != nil {
		t.Fatal(err)
	}
	app := bot.New(client)
	actor := bot.NewKey[int64]()
	app.Use(func(next updates.Handler) updates.Handler {
		return func(ctx context.Context, u *models.Update) error {
			if u.CallbackQuery == nil || u.CallbackQuery.From == nil {
				return nil
			}
			return next(actor.With(ctx, u.CallbackQuery.From.ID), u)
		}
	})
	check := bot.RequireAdmin(client, models.NumericChatID(-100), func(a *models.ChatMemberAdministrator) bool { return a.CanDeleteMessages }, nil)
	admin := app.Group(check)
	var approved []int64
	admin.Callback("moderate", func(c *bot.Context) error {
		if id, ok := actor.Get(c); ok {
			approved = append(approved, id)
		}
		return nil
	})
	h, err := app.Handler()
	if err != nil {
		t.Fatal(err)
	}
	query := &models.CallbackQuery{From: &models.User{ID: 42}, Data: models.Ptr("moderate")}
	for _, role = range []string{"member", "administrator"} {
		if err := h(context.Background(), &models.Update{CallbackQuery: query}); err != nil {
			t.Fatal(err)
		}
	}
	if len(approved) != 1 || approved[0] != 42 {
		t.Fatal(approved)
	}
}

func TestMiniAppAndStartLink(t *testing.T) {
	start, err := deeplink.Start("example_bot", "catalog")
	if err != nil {
		t.Fatal(err)
	}
	kb, err := keyboard.NewInline().URL("Start", start).Row().WebApp("Open", "https://example.org/app").BuildChecked()
	if err != nil || len(kb.InlineKeyboard) != 2 {
		t.Fatal(err)
	}
	// Supply your server-side bot token here. The client sends Authorization: tma <initData>.
	endpoint := miniapp.Auth("1:mock", 5*time.Minute, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, ok := miniapp.UserFromContext(r.Context())
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		fmt.Fprintf(w, "Welcome, user %d", user.ID)
	}))
	req := httptest.NewRequest(http.MethodGet, "/profile", nil)
	w := httptest.NewRecorder()
	endpoint.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatal(w.Code)
	}
}
