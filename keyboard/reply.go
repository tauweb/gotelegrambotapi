package keyboard

import "github.com/tauweb/gotelegrambotapi/models"

// Reply builds a custom reply keyboard from nonempty rows.
// To remove a keyboard, use RemoveReply instead of an empty grid.
func Reply(rows ...[]*models.KeyboardButton) *models.ReplyKeyboardMarkup {
	grid := make([][]*models.KeyboardButton, 0, len(rows))
	for _, row := range rows {
		if len(row) > 0 {
			grid = append(grid, append([]*models.KeyboardButton(nil), row...))
		}
	}
	return &models.ReplyKeyboardMarkup{Keyboard: grid}
}

// ReplyRow groups reply buttons from left to right.
func ReplyRow(buttons ...*models.KeyboardButton) []*models.KeyboardButton {
	return buttons
}

// Text constructs a reply button that sends its label as a message.
func Text(label string) *models.KeyboardButton {
	return &models.KeyboardButton{Text: label}
}

// RequestContact asks the user to share their phone number in a private chat.
func RequestContact(label string) *models.KeyboardButton {
	return &models.KeyboardButton{Text: label, RequestContact: models.Ptr(true)}
}

// RemoveReply asks the client to remove the current custom reply keyboard.
func RemoveReply() *models.ReplyKeyboardRemove {
	return &models.ReplyKeyboardRemove{RemoveKeyboard: true}
}
func RequestLocation(label string) *models.KeyboardButton {
	return &models.KeyboardButton{Text: label, RequestLocation: models.Ptr(true)}
}
func RequestPoll(label string) *models.KeyboardButton {
	return &models.KeyboardButton{Text: label, RequestPoll: &models.KeyboardButtonPollType{}}
}
func RequestUser(label string, request models.KeyboardButtonRequestUsers) *models.KeyboardButton {
	return &models.KeyboardButton{Text: label, RequestUsers: &request}
}
func RequestChat(label string, request models.KeyboardButtonRequestChat) *models.KeyboardButton {
	return &models.KeyboardButton{Text: label, RequestChat: &request}
}
func ReplyWebApp(label, url string) *models.KeyboardButton {
	return &models.KeyboardButton{Text: label, WebApp: &models.WebAppInfo{URL: url}}
}
