// Package keyboard provides helpers for constructing Telegram keyboards.
package keyboard

import "github.com/tauweb/gotelegrambotapi/models"

// Inline builds markup from explicit rows, omitting empty rows.
// With no buttons it returns an empty grid, useful when clearing markup.
func Inline(rows ...[]*models.InlineKeyboardButton) *models.InlineKeyboardMarkup {
	grid := make([][]*models.InlineKeyboardButton, 0, len(rows))
	for _, row := range rows {
		if len(row) > 0 {
			grid = append(grid, append([]*models.InlineKeyboardButton(nil), row...))
		}
	}
	return &models.InlineKeyboardMarkup{InlineKeyboard: grid}
}

// Row groups inline buttons from left to right.
func Row(buttons ...*models.InlineKeyboardButton) []*models.InlineKeyboardButton {
	return buttons
}

// Callback constructs a button that sends data unchanged in a callback query.
// Telegram requires data to be 1 to 64 bytes.
func Callback(text, data string) *models.InlineKeyboardButton {
	return &models.InlineKeyboardButton{Text: text, CallbackData: &data}
}

// URL constructs a button that opens a link.
func URL(text, url string) *models.InlineKeyboardButton {
	return &models.InlineKeyboardButton{Text: text, URL: &url}
}

// WebApp opens a Mini App in a private chat with the bot.
// Pass the HTTPS URL of the app.
func WebApp(label, url string) *models.InlineKeyboardButton {
	return &models.InlineKeyboardButton{Text: label, WebApp: &models.WebAppInfo{URL: url}}
}
func Login(label, url string) *models.InlineKeyboardButton {
	return &models.InlineKeyboardButton{Text: label, LoginURL: &models.LoginUrl{URL: url}}
}
func Query(label, query string) *models.InlineKeyboardButton {
	return &models.InlineKeyboardButton{Text: label, SwitchInlineQuery: &query}
}
func QueryChat(label, query string) *models.InlineKeyboardButton {
	return &models.InlineKeyboardButton{Text: label, SwitchInlineQueryCurrentChat: &query}
}
func CopyText(label, text string) *models.InlineKeyboardButton {
	return &models.InlineKeyboardButton{Text: label, CopyText: &models.CopyTextButton{Text: text}}
}
