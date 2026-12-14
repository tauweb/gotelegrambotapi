package updates

import (
	"encoding/json"
	"testing"

	"github.com/tauweb/gotelegrambotapi"
)

func TestAllowPreservesFilterSemantics(t *testing.T) {
	for _, tt := range []struct {
		filter *[]string
		want   string
	}{
		{nil, "{}"},
		{Allow(), `{"allowed_updates":[]}`},
		{Allow(Message, CallbackQuery), `{"allowed_updates":["message","callback_query"]}`},
	} {
		got, err := json.Marshal(gotelegrambotapi.GetUpdatesParams{AllowedUpdates: tt.filter})
		if err != nil || string(got) != tt.want {
			t.Errorf("got %s (%v), want %s", got, err, tt.want)
		}
	}
}
