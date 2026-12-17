package bot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/botmock"
	"github.com/tauweb/gotelegrambotapi/models"
)

func TestMembershipDecisions(t *testing.T) {
	for _, tc := range []struct {
		status                                     string
		restricted, delete, member, admin, allowed bool
	}{
		{"creator", false, false, true, true, true},
		{"administrator", false, true, true, true, true},
		{"administrator", false, false, true, true, false},
		{"member", false, false, true, false, false},
		{"restricted", true, false, true, false, false},
		{"restricted", false, false, false, false, false},
		{"left", false, false, false, false, false},
		{"kicked", false, false, false, false, false},
		{"future", true, true, false, false, false},
	} {
		var m models.ChatMember
		raw := fmt.Sprintf(`{"status":%q,"is_member":%t,"can_delete_messages":%t,"user":{"id":7}}`, tc.status, tc.restricted, tc.delete)
		if err := json.Unmarshal([]byte(raw), &m); err != nil {
			t.Fatal(err)
		}
		canDelete := m.HasAdminRights(func(a *models.ChatMemberAdministrator) bool { return a.CanDeleteMessages })
		if m.IsMember() != tc.member || m.IsAdmin() != tc.admin || canDelete != tc.allowed || m.HasAdminRights(nil) {
			t.Fatal(tc)
		}
	}
}

func TestRequireMember(t *testing.T) {
	ctx := context.Background()
	calls, granted, denied := 0, 0, 0
	body := `{"ok":true,"result":{"status":"member","user":{"id":7}}}`
	c, err := botmock.New(func(method string, r *http.Request) (int, string) {
		calls++
		var p struct {
			ChatID int64 `json:"chat_id"`
			UserID int64 `json:"user_id"`
		}
		if e := json.NewDecoder(r.Body).Decode(&p); e != nil || method != "getChatMember" || p.ChatID != -100 || p.UserID != 7 {
			t.Fatal(e, p, method)
		}
		return 200, body
	})
	if err != nil {
		t.Fatal(err)
	}
	h := RequireMember(c, models.NumericChatID(-100), models.ChatMember.IsMember, func(context.Context, *models.Update) error { denied++; return nil })(func(context.Context, *models.Update) error { granted++; return nil })
	u := &models.Update{CallbackQuery: &models.CallbackQuery{From: &models.User{ID: 7}}}
	if err = h(ctx, u); err != nil {
		t.Fatal(err)
	}
	body = `{"ok":true,"result":{"status":"left","user":{"id":7}}}`
	if err = h(ctx, &models.Update{Message: &models.Message{From: u.CallbackQuery.From}}); err != nil {
		t.Fatal(err)
	}
	if err = h(ctx, &models.Update{Message: &models.Message{SenderChat: &models.Chat{ID: 3}, From: &models.User{ID: 9}}}); err != nil {
		t.Fatal(err)
	}
	for _, body = range []string{`{"ok":true,"result":{"status":"future","user":{"id":7}}}`, `{"ok":true,"result":{"status":"creator","user":{"id":8}}}`} {
		if e := h(ctx, u); !errors.Is(e, gotelegrambotapi.ErrUnknownMembership) {
			t.Fatal(e)
		}
	}
	body = `{"ok":false,"error_code":429}`
	if e := h(ctx, u); !gotelegrambotapi.IsRateLimited(e) {
		t.Fatal(e)
	}
	if calls != 5 || granted != 1 || denied != 2 {
		t.Fatal(calls, granted, denied)
	}
}
