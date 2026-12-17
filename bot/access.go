package bot

import (
	"context"
	"errors"

	"github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/updates"
)

// RequireMember checks the sender in a fixed target chat. Use ChatMember.IsMember
// for subscriptions or ChatMember.IsAdmin for role checks. Lookup errors are
// returned without invoking denied. A nil denied silently acknowledges denials.
func RequireMember(client *gotelegrambotapi.Client, chat models.ChatID, allow func(models.ChatMember) bool, denied updates.Handler) Middleware {
	return func(next updates.Handler) updates.Handler {
		return func(ctx context.Context, u *models.Update) error {
			if client == nil || allow == nil || next == nil {
				return errors.New("bot: invalid membership middleware")
			}
			user := sender(u)
			if m := sourceMessage(u); m != nil && m.SenderChat != nil && u.CallbackQuery == nil {
				// Telegram may supply a placeholder user for messages sent as a chat.
				user = nil
			}
			if user != nil && user.ID > 0 {
				ok, err := client.CheckMember(ctx, chat, user.ID, allow)
				if err != nil {
					return err
				}
				if ok {
					return next(ctx, u)
				}
			}
			if denied != nil {
				return denied(ctx, u)
			}
			return nil
		}
	}
}
