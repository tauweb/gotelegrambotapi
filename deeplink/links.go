// Package deeplink builds Telegram start links.
package deeplink

import (
	"errors"
	"regexp"
	"strings"
)

var username = regexp.MustCompile("^[a-zA-Z0-9_]{1,32}$")
var payload = regexp.MustCompile("^[a-zA-Z0-9_-]{1,64}$")

func Start(bot, data string) (string, error)      { return link(bot, "start", data) }
func StartGroup(bot, data string) (string, error) { return link(bot, "startgroup", data) }
func link(bot, key, data string) (string, error) {
	bot = strings.TrimPrefix(bot, "@")
	if !username.MatchString(bot) || !payload.MatchString(data) {
		return "", errors.New("deeplink: invalid username or payload")
	}
	return "https://t.me/" + bot + "?" + key + "=" + data, nil
}
