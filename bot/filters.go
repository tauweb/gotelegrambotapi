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
		return ok && command.Name == name && command.AddressedTo(botUsername)
	}
}

// CallbackData matches a callback query with exactly the supplied data.
func CallbackData(data string) Filter {
	return func(update *models.Update) bool {
		return update != nil && update.CallbackQuery != nil &&
			update.CallbackQuery.Data != nil && *update.CallbackQuery.Data == data
	}
}

// TextMatch filters new text messages. Pass a regexp's MatchString method
// for regular expressions. Captions and edited messages are excluded.
func TextMatch(match func(string) bool) Filter {
	return func(u *models.Update) bool {
		return match != nil && u != nil && u.Message != nil && u.Message.Text != nil && match(*u.Message.Text)
	}
}

// TextExact matches a literal, case-sensitive message.
func TextExact(s string) Filter { return TextMatch(func(text string) bool { return text == s }) }

// TextPrefix matches a case-sensitive message prefix.
func TextPrefix(s string) Filter {
	return TextMatch(func(text string) bool { return strings.HasPrefix(text, s) })
}

// TextContains matches a literal substring.
func TextContains(s string) Filter {
	return TextMatch(func(text string) bool { return strings.Contains(text, s) })
}
