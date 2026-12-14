package bot

import (
	"strings"

	"github.com/tauweb/gotelegrambotapi/models"
)

// CallbackPrefix matches prefix followed by ":" and a nonempty payload.
// For example, "order:confirm" matches "order:confirm:42".
func CallbackPrefix(prefix string) Filter {
	return func(update *models.Update) bool {
		if update == nil {
			return false
		}
		_, ok := callbackPayload(update.CallbackQuery, prefix)
		return ok
	}
}

// CallbackArgs returns the colon-separated payload after prefix. Empty
// arguments within the payload are retained. The caller validates their meaning.
func CallbackArgs(query *models.CallbackQuery, prefix string) ([]string, bool) {
	payload, ok := callbackPayload(query, prefix)
	if !ok {
		return nil, false
	}
	return strings.Split(payload, ":"), true
}

func callbackPayload(query *models.CallbackQuery, prefix string) (string, bool) {
	if query == nil || query.Data == nil || prefix == "" || strings.HasSuffix(prefix, ":") {
		return "", false
	}
	tail, ok := strings.CutPrefix(*query.Data, prefix)
	if !ok || len(tail) < 2 || tail[0] != ':' {
		return "", false
	}
	return tail[1:], true
}
