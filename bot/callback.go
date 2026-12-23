package bot

import (
	"slices"
	"strconv"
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

// CallbackFields holds the colon-delimited fields following a callback action.
type CallbackFields []string

// ParseCallback requires an allowed action and an exact field count.
// Empty fields are preserved, so malformed numbers can be reported separately.
func ParseCallback(data string, count int, actions ...string) (string, CallbackFields, bool) {
	action, tail, hasArgs := strings.Cut(data, ":")
	if action == "" || !slices.Contains(actions, action) || count < 0 {
		return "", nil, false
	}
	if !hasArgs {
		if count == 0 {
			return action, nil, true
		}
		return "", nil, false
	}
	if strings.Count(tail, ":")+1 != count {
		return "", nil, false
	}
	return action, strings.Split(tail, ":"), true
}

// Int64 reads a signed decimal field, rejecting missing or overflowing values.
func (f CallbackFields) Int64(i int) (int64, error) {
	if i < 0 || i >= len(f) {
		return 0, strconv.ErrSyntax
	}
	return strconv.ParseInt(f[i], 10, 64)
}

// Int reads a signed decimal field at platform width.
func (f CallbackFields) Int(i int) (int, error) {
	if i < 0 || i >= len(f) {
		return 0, strconv.ErrSyntax
	}
	return strconv.Atoi(f[i])
}
