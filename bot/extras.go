package bot

import (
	"context"
	"errors"
	"strconv"

	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/updates"
)

func InChatID(id int64) Filter {
	return func(u *models.Update) bool {
		c := messageChat(u)
		return c != nil && id != 0 && c.ID == id
	}
}

func FromUser(id int64) Filter {
	return func(u *models.Update) bool {
		user := sender(u)
		return user != nil && id != 0 && user.ID == id
	}
}

func sender(u *models.Update) *models.User {
	if u == nil {
		return nil
	}
	if u.ShippingQuery != nil {
		return u.ShippingQuery.From
	}
	if u.PreCheckoutQuery != nil {
		return u.PreCheckoutQuery.From
	}
	if u.ChosenInlineResult != nil {
		return u.ChosenInlineResult.From
	}
	if u.ChatMember != nil {
		return u.ChatMember.From
	}
	if u.MyChatMember != nil {
		return u.MyChatMember.From
	}
	if u.ChatJoinRequest != nil {
		return u.ChatJoinRequest.From
	}
	if u.PollAnswer != nil {
		return u.PollAnswer.User
	}
	if u.InlineQuery != nil {
		return u.InlineQuery.From
	}
	if u.MessageReaction != nil {
		return u.MessageReaction.User
	}
	if u.CallbackQuery != nil {
		return u.CallbackQuery.From
	}
	if m := sourceMessage(u); m != nil {
		return m.From
	}
	return nil
}

func Edited(u *models.Update) bool {
	return u != nil && (u.EditedMessage != nil || u.EditedBusinessMessage != nil || u.EditedChannelPost != nil)
}
func Reply(u *models.Update) bool { m := sourceMessage(u); return m != nil && m.ReplyToMessage != nil }

// Media matches common photo, audio, video, sticker and document messages.
func Media(u *models.Update) bool {
	m := sourceMessage(u)
	return m != nil && (m.Photo != nil || m.Video != nil || m.Document != nil || m.Audio != nil || m.Animation != nil || m.Voice != nil || m.VideoNote != nil || m.Sticker != nil || m.LivePhoto != nil)
}

func CallbackInt64(q *models.CallbackQuery, prefix string) (int64, bool) {
	args, ok := CallbackArgs(q, prefix)
	if !ok || len(args) != 1 {
		return 0, false
	}
	v, err := strconv.ParseInt(args[0], 10, 64)
	return v, err == nil
}

var ErrPanic = errors.New("bot: handler panicked")

// Recover returns ErrPanic without acknowledging a failed update.
func Recover(next updates.Handler) updates.Handler {
	return func(ctx context.Context, u *models.Update) (err error) {
		defer func() {
			if recover() != nil {
				err = ErrPanic
			}
		}()
		return next(ctx, u)
	}
}

type updateKey struct{}

func WithUpdate(next updates.Handler) updates.Handler {
	return func(ctx context.Context, u *models.Update) error {
		return next(context.WithValue(ctx, updateKey{}, u), u)
	}
}
func UpdateFromContext(ctx context.Context) *models.Update {
	u, _ := ctx.Value(updateKey{}).(*models.Update)
	return u
}
func ChatFromContext(ctx context.Context) *models.Chat { return messageChat(UpdateFromContext(ctx)) }
func UserFromContext(ctx context.Context) *models.User { return sender(UpdateFromContext(ctx)) }
