package bot

import (
	"context"
	"errors"
	"slices"
	"sync"

	"github.com/tauweb/gotelegrambotapi/models"
)

// Registration identifies one live route. Unregister is safe from inside a handler.
type Registration struct {
	registry *liveRoutes
	route    Route
}

type liveRoutes struct {
	mu      sync.RWMutex
	entries []*Registration
}

func (l *liveRoutes) add(route Route) (*Registration, error) {
	if route.Match == nil || route.Handle == nil {
		return nil, errors.New("bot: live route requires a filter and handler")
	}
	entry := &Registration{registry: l, route: route}
	l.mu.Lock()
	l.entries = append(l.entries, entry)
	l.mu.Unlock()
	return entry, nil
}

// Unregister removes this route once. Updates already dispatching may finish.
func (r *Registration) Unregister() bool {
	if r == nil || r.registry == nil {
		return false
	}
	l := r.registry
	l.mu.Lock()
	defer l.mu.Unlock()
	i := slices.Index(l.entries, r)
	if i < 0 {
		return false
	}
	// Never mutate slices being read by in-flight handlers.
	l.entries = slices.Delete(slices.Clone(l.entries), i, i+1)
	return true
}

func (l *liveRoutes) dispatch(ctx context.Context, u *models.Update) (bool, error) {
	l.mu.RLock()
	entries := l.entries
	l.mu.RUnlock()
	for _, e := range entries {
		if e.route.Match(u) {
			return true, e.route.Handle(ctx, u)
		}
	}
	return false, nil
}

// Register adds a route after static filters and before the fallback.
// Live routes run in registration order. The first match wins.
func (r *Router) Register(route Route) (*Registration, error) { return r.live.add(route) }

// Register adds a live filter to running App handlers after named routes
// and before ordinary event filters. Global middleware still applies.
func (a *App) Register(match Filter, h Handler, m ...Middleware) (*Registration, error) {
	if h == nil {
		return nil, errors.New("bot: missing live handler")
	}
	for _, mw := range m {
		if mw == nil {
			return nil, errors.New("bot: nil live middleware")
		}
	}
	return a.live.add(Route{Match: match, Handle: routeHandler(a.client, h, m)})
}
