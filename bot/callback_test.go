package bot

import (
	"slices"
	"testing"

	"github.com/tauweb/gotelegrambotapi/models"
)

func TestCallbackPrefixAndArgs(t *testing.T) {
	const prefix = "order:confirm"
	match := CallbackPrefix(prefix)
	for _, tt := range []struct {
		data *string
		want []string
	}{
		{models.Ptr("order:confirm:42"), []string{"42"}},
		{models.Ptr("order:confirm:42::yes"), []string{"42", "", "yes"}},
		{models.Ptr("order:confirmed:42"), nil},
		{models.Ptr("order:confirm:"), nil},
		{models.Ptr("order:confirm"), nil},
		{nil, nil},
	} {
		query := &models.CallbackQuery{Data: tt.data}
		args, ok := CallbackArgs(query, prefix)
		wantMatch := tt.want != nil
		if ok != wantMatch || !slices.Equal(args, tt.want) || match(&models.Update{CallbackQuery: query}) != wantMatch {
			t.Errorf("data=%v: got %q (%t), want %q (%t)", tt.data, args, ok, tt.want, wantMatch)
		}
	}
	if match(nil) || CallbackPrefix("")(&models.Update{CallbackQuery: &models.CallbackQuery{Data: models.Ptr(":42")}}) {
		t.Fatal("matched an absent update or an empty prefix")
	}
}
