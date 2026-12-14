package bot

import "github.com/tauweb/gotelegrambotapi/updates"

// Middleware wraps an update handler. It may return without calling next.
type Middleware func(next updates.Handler) updates.Handler

// Chain wraps handler so that the first middleware runs outermost.
// Build the chain once before passing it to polling or webhook delivery.
func Chain(handler updates.Handler, middleware ...Middleware) updates.Handler {
	for i := len(middleware) - 1; i >= 0; i-- {
		handler = middleware[i](handler)
	}
	return handler
}
