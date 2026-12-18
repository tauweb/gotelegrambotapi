package bot

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// Run cancels serve on parent cancellation, interrupt or SIGTERM, then
// invokes shutdown hooks in order with a shared deadline. Serve must honor
// cancellation and join its workers. Hooks must honor their deadline.
func Run(parent context.Context, timeout time.Duration, serve func(context.Context) error, shutdown ...func(context.Context) error) error {
	if parent == nil || timeout <= 0 || serve == nil {
		return errors.New("bot: invalid runtime configuration")
	}
	for _, hook := range shutdown {
		if hook == nil {
			return errors.New("bot: nil shutdown hook")
		}
	}
	ctx, stop := signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM)
	defer stop()
	err := ctx.Err()
	if err == nil {
		err = serve(ctx)
	}
	if ctx.Err() == context.Canceled && err == context.Canceled {
		err = nil
	}
	stop()
	drain, cancel := context.WithTimeout(context.WithoutCancel(parent), timeout)
	defer cancel()
	for _, hook := range shutdown {
		err = errors.Join(err, hook(drain))
	}
	return errors.Join(err, drain.Err())
}
