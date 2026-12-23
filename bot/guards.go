package bot

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	api "github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/updates"
)

// RouteLogging adds a static route label without logging message contents.
func RouteLogging(logger *slog.Logger, name string) Middleware {
	if logger == nil {
		logger = slog.Default()
	}
	return Logging(logger.With("route", name))
}

// RequireAdmin checks a fixed chat. Owners pass any non-nil rights check.
// Pass nil for any administrator or owner.
func RequireAdmin(client *api.Client, chat models.ChatID, rights func(*models.ChatMemberAdministrator) bool, denied updates.Handler) Middleware {
	return RequireMember(client, chat, func(member models.ChatMember) bool {
		if rights == nil {
			return member.IsAdmin()
		}
		return member.HasAdminRights(rights)
	}, denied)
}

// AntiFlood limits messages and callbacks per sender in a fixed window.
// A nil denied handler silently acknowledges excess updates. Payment events
// and updates without a user bypass the limiter.
func AntiFlood(limit int, window time.Duration, denied updates.Handler) (Middleware, error) {
	if limit < 1 || window <= 0 {
		return nil, errors.New("bot: invalid flood limit")
	}
	type bucket struct {
		until time.Time
		count int
	}
	var mu sync.Mutex
	seen := make(map[int64]bucket)
	var sweep time.Time
	allow := func(id int64) bool {
		mu.Lock()
		defer mu.Unlock()
		now := time.Now()
		if !now.Before(sweep) {
			for key, b := range seen {
				if !now.Before(b.until) {
					delete(seen, key)
				}
			}
			sweep = now.Add(window)
		}
		b := seen[id]
		if !now.Before(b.until) {
			b = bucket{until: now.Add(window)}
		}
		if b.count >= limit {
			return false
		}
		b.count++
		seen[id] = b
		return true
	}
	return func(next updates.Handler) updates.Handler {
		return func(ctx context.Context, u *models.Update) error {
			user := sender(u)
			m := sourceMessage(u)
			if user == nil || user.ID <= 0 || u.PreCheckoutQuery != nil || u.ShippingQuery != nil || u.PurchasedPaidMedia != nil || (m != nil && (m.SenderChat != nil || m.SuccessfulPayment != nil || m.RefundedPayment != nil)) || allow(user.ID) {
				return next(ctx, u)
			}
			if denied != nil {
				return denied(ctx, u)
			}
			return nil
		}
	}, nil
}

// RequirePermissions requires all specified grants in chat. Owners pass.
// A zero requirement admits only administrators and owners.
func RequirePermissions(client *api.Client, chat models.ChatID, need models.AdminPermissions, denied updates.Handler) Middleware {
	return RequireMember(client, chat, func(member models.ChatMember) bool { return member.Allows(need) }, denied)
}
