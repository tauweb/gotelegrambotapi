// Package bot provides optional routing for Telegram updates.
package bot

import (
	"context"
	"fmt"
	"slices"

	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/updates"
)

// Filter reports whether a route handles an update.
type Filter func(*models.Update) bool

// Route pairs a filter with a handler. A nil filter matches every update.
type Route struct {
	Match  Filter
	Handle updates.Handler
}

// Router checks routes in order and invokes at most one handler.
// Filters and handlers must support concurrent calls when used with webhooks.
type Router struct {
	routes []Route
	live   liveRoutes
}

// NewRouter copies the route list. Put any unfiltered fallback last.
func NewRouter(routes ...Route) (*Router, error) {
	for i, route := range routes {
		if route.Handle == nil {
			return nil, fmt.Errorf("bot: route %d has no handler", i)
		}
		if route.Match == nil && i != len(routes)-1 {
			return nil, fmt.Errorf("bot: unfiltered route %d must be last", i)
		}
	}
	return &Router{routes: slices.Clone(routes)}, nil
}

// Handle can be passed directly to polling or webhook helpers.
// Unmatched updates are ignored; handler errors are returned unchanged.
func (r *Router) Handle(ctx context.Context, update *models.Update) error {
	if update == nil {
		return nil
	}
	var fallback updates.Handler
	for _, route := range r.routes {
		if route.Match == nil {
			fallback = route.Handle
			break
		}
		if route.Match(update) {
			return route.Handle(ctx, update)
		}
	}
	if matched, err := r.live.dispatch(ctx, update); matched {
		return err
	}
	if fallback != nil {
		return fallback(ctx, update)
	}
	return nil
}
