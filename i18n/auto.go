package i18n

import (
	"context"
	"errors"

	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/updates"
)

type catalogKey struct{}

// Auto makes the catalog available to bound Context translation helpers.
func Auto(c *Catalog) func(updates.Handler) updates.Handler {
	return func(next updates.Handler) updates.Handler {
		return func(ctx context.Context, u *models.Update) error {
			if c == nil {
				return errors.New("i18n: missing catalog")
			}
			return next(context.WithValue(ctx, catalogKey{}, c), u)
		}
	}
}
func FromContext(ctx context.Context) (*Catalog, bool) {
	c, ok := ctx.Value(catalogKey{}).(*Catalog)
	return c, ok
}
