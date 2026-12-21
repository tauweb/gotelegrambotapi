package bot

import (
	"slices"

	"github.com/tauweb/gotelegrambotapi/models"
)

// All matches when every filter matches. An empty set matches any update;
// a nil filter is treated as a non-match.
func All(filters ...Filter) Filter {
	filters = slices.Clone(filters)
	return func(update *models.Update) bool {
		for _, match := range filters {
			if match == nil || !match(update) {
				return false
			}
		}
		return true
	}
}

// Any matches when at least one filter matches. Nil filters are ignored.
func Any(filters ...Filter) Filter {
	filters = slices.Clone(filters)
	return func(update *models.Update) bool {
		for _, match := range filters {
			if match != nil && match(update) {
				return true
			}
		}
		return false
	}
}

// Not inverts a filter. A nil filter is treated as a non-match before inversion.
func Not(match Filter) Filter {
	return func(update *models.Update) bool {
		return match == nil || !match(update)
	}
}

// InChat matches the chat type of message updates or callbacks with a chat.
// Inline callbacks without a message do not match.
func InChat(kind models.ChatType) Filter {
	return func(update *models.Update) bool {
		chat := messageChat(update)
		return kind != "" && chat != nil && chat.Type == kind
	}
}

func sourceMessage(update *models.Update) *models.Message {
	if update == nil {
		return nil
	}
	for _, msg := range [...]*models.Message{
		update.Message, update.EditedMessage, update.ChannelPost,
		update.EditedChannelPost, update.BusinessMessage, update.EditedBusinessMessage,
		update.GuestMessage,
	} {
		if msg != nil {
			return msg
		}
	}
	return nil
}

func messageChat(update *models.Update) *models.Chat {
	if update == nil {
		return nil
	}
	if update.ChatMember != nil {
		return update.ChatMember.Chat
	}
	if update.MyChatMember != nil {
		return update.MyChatMember.Chat
	}
	if update.ChatJoinRequest != nil {
		return update.ChatJoinRequest.Chat
	}
	if update.ChatBoost != nil {
		return update.ChatBoost.Chat
	}
	if update.RemovedChatBoost != nil {
		return update.RemovedChatBoost.Chat
	}
	if update.MessageReaction != nil {
		return update.MessageReaction.Chat
	}
	if update.MessageReactionCount != nil {
		return update.MessageReactionCount.Chat
	}
	if msg := sourceMessage(update); msg != nil {
		return msg.Chat
	}
	if cb := update.CallbackQuery; cb != nil && cb.Message != nil {
		switch msg := cb.Message.Variant().(type) {
		case *models.Message:
			if msg != nil {
				return msg.Chat
			}
		case *models.InaccessibleMessage:
			if msg != nil {
				return msg.Chat
			}
		}
	}
	return nil
}
