package bot

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/updates"
)

// CommandRoute describes a visible command. Name omits the slash.
type CommandRoute struct {
	Name, Description string
	Handle            updates.Handler
}

var commandName = regexp.MustCompile("^[a-z0-9_]{1,32}$")

// CommandMenu builds routes and matching menu parameters without network I/O.
// Set Scope and LanguageCode on the result before calling SetMyCommands.
// Menu visibility does not authorize a command.
func CommandMenu(username string, commands ...CommandRoute) ([]Route, *gotelegrambotapi.SetMyCommandsParams, error) {
	if len(commands) == 0 || len(commands) > 100 {
		return nil, nil, errors.New("bot: expected 1 to 100 commands")
	}
	seen := make(map[string]bool, len(commands))
	routes := make([]Route, 0, len(commands))
	params := new(gotelegrambotapi.SetMyCommandsParams)
	for i, c := range commands {
		if !commandName.MatchString(c.Name) || seen[c.Name] || c.Handle == nil || strings.TrimSpace(c.Description) == "" || !utf8.ValidString(c.Description) || utf8.RuneCountInString(c.Description) > 256 {
			return nil, nil, fmt.Errorf("bot: invalid or duplicate command at index %d", i)
		}
		seen[c.Name] = true
		routes = append(routes, Route{Match: Command(c.Name, username), Handle: c.Handle})
		params.Commands = append(params.Commands, &models.BotCommand{Command: c.Name, Description: c.Description})
	}
	return routes, params, nil
}
