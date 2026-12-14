package bot

import (
	"strings"
	"unicode"

	"github.com/tauweb/gotelegrambotapi/models"
)

// ParsedCommand contains a command name without "/", optional bot username
// without "@", and the remaining text with surrounding whitespace removed.
type ParsedCommand struct {
	Name     string
	Username string
	Args     string
}

// ParseCommand reads a leading Telegram bot_command entity from a text message.
// It does not check whether the command is addressed to the current bot.
func ParseCommand(msg *models.Message) (ParsedCommand, bool) {
	if msg == nil || msg.Text == nil || msg.Entities == nil {
		return ParsedCommand{}, false
	}
	text := *msg.Text
	end := strings.IndexFunc(text, unicode.IsSpace)
	if end < 0 {
		end = len(text)
	}
	token := text[:end]
	name, hasSlash := strings.CutPrefix(token, "/")
	name, username, addressed := strings.Cut(name, "@")
	if !hasSlash || name == "" || addressed && (username == "" || strings.Contains(username, "@")) {
		return ParsedCommand{}, false
	}
	for _, entity := range *msg.Entities {
		if entity == nil || entity.Type != models.MessageEntityBotCommand || entity.Offset != 0 {
			continue
		}
		if value, ok := entity.TextFrom(text); ok && value == token {
			return ParsedCommand{Name: name, Username: username, Args: strings.TrimSpace(text[end:])}, true
		}
	}
	return ParsedCommand{}, false
}
