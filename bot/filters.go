package bot

import (
	"strings"

	"github.com/tauweb/gotelegrambotapi/models"
)

// Command matches a leading bot_command in a new text message. Pass a command
// name without "/" and the bot's username without "@". With no username,
// commands explicitly addressed to any bot are ignored.
func Command(name, botUsername string) Filter {
	return func(update *models.Update) bool {
		if name == "" || update == nil {
			return false
		}
		command, ok := ParseCommand(update.Message)
		return ok && command.Name == name &&
			(command.Username == "" || strings.EqualFold(command.Username, botUsername))
	}
}

// CallbackData matches a callback query with exactly the supplied data.
func CallbackData(data string) Filter {
	return func(update *models.Update) bool {
		return update != nil && update.CallbackQuery != nil &&
			update.CallbackQuery.Data != nil && *update.CallbackQuery.Data == data
	}
}
