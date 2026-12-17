package gotelegrambotapi

import (
	"context"
	"errors"

	"github.com/tauweb/gotelegrambotapi/models"
)

// ErrUnknownMembership means Telegram did not return a known role for the requested user.
var ErrUnknownMembership = errors.New("telegrambotapi: cannot verify chat membership")

// CheckMember runs a local permission check against a fresh getChatMember result.
// A negative decision is distinct from a failed lookup.
func (c *Client) CheckMember(ctx context.Context, chat models.ChatID, userID int64, allow func(models.ChatMember) bool) (bool, error) {
	if userID <= 0 || allow == nil {
		return false, errors.New("telegrambotapi: invalid membership check")
	}
	member, err := c.GetChatMember(ctx, &GetChatMemberParams{ChatID: chat, UserID: userID})
	if err != nil {
		return false, err
	}
	if user := member.User(); user == nil || user.ID != userID || member.Status() == "" {
		return false, ErrUnknownMembership
	}
	return allow(member), nil
}
