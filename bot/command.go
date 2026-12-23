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
	cmd, token, ok := parseCommandText(text)
	if !ok {
		return ParsedCommand{}, false
	}
	for _, entity := range *msg.Entities {
		if entity == nil || entity.Type != models.MessageEntityBotCommand || entity.Offset != 0 {
			continue
		}
		if value, ok := entity.TextFrom(text); ok && value == token {
			return cmd, true
		}
	}
	return ParsedCommand{}, false
}

// ParseCommandText parses slash commands without requiring Telegram entities.
// It accepts leading whitespace and localized names, preserving case and
// internal argument whitespace. Use ParseCommand to require a bot_command entity.
func ParseCommandText(text string) (ParsedCommand, bool) {
	cmd, _, ok := parseCommandText(strings.TrimLeftFunc(text, unicode.IsSpace))
	return cmd, ok
}

// AddressedTo accepts unqualified commands or a matching bot username,
// compared case-insensitively. The leading @ on username is optional.
func (c ParsedCommand) AddressedTo(username string) bool {
	return c.Username == "" || strings.EqualFold(c.Username, strings.TrimPrefix(username, "@"))
}

func parseCommandText(text string) (ParsedCommand, string, bool) {
	end := strings.IndexFunc(text, unicode.IsSpace)
	if end < 0 {
		end = len(text)
	}
	token := text[:end]
	name, hasSlash := strings.CutPrefix(token, "/")
	name, username, addressed := strings.Cut(name, "@")
	if !hasSlash || name == "" || addressed && (username == "" || strings.Contains(username, "@")) {
		return ParsedCommand{}, "", false
	}
	return ParsedCommand{Name: name, Username: username, Args: strings.TrimSpace(text[end:])}, token, true
}

// MatchCommandText matches a plain slash command addressed to username.
// Names may include a leading slash. Unicode lowercasing supports local aliases.
func MatchCommandText(text, username string, names ...string) (ParsedCommand, bool) {
	cmd, ok := ParseCommandText(text)
	if !ok || !cmd.AddressedTo(username) {
		return ParsedCommand{}, false
	}
	name := strings.ToLower(cmd.Name)
	for _, candidate := range names {
		if name == strings.ToLower(strings.TrimPrefix(candidate, "/")) {
			return cmd, true
		}
	}
	return ParsedCommand{}, false
}

// CommandText matches a new text message without requiring command entities.
// Use Command when Telegram entity validation is required.
func CommandText(username string, names ...string) Filter {
	return TextMatch(func(text string) bool { _, ok := MatchCommandText(text, username, names...); return ok })
}
