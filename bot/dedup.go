package bot

import (
	"context"
	"sync"
	"time"

	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/updates"
)

// Deduplicate shares one successful result per update ID within ttl.
// Concurrent duplicates wait for completion and can retry failures.
func Deduplicate(ttl time.Duration) Middleware {
	return func(next updates.Handler) updates.Handler {
		return deduplicator(ttl, map[int64]*entry{}, nil)(next)
	}
}

type entry struct {
	done  chan struct{}
	until time.Time
}

func deduplicator(ttl time.Duration, seen map[int64]*entry, save func(map[int64]*entry) error) Middleware {
	var mu sync.Mutex
	var sweep time.Time
	return func(next updates.Handler) updates.Handler {
		return func(ctx context.Context, u *models.Update) (err error) {
			if ttl <= 0 || u == nil || u.UpdateID <= 0 {
				return next(ctx, u)
			}
			id := u.UpdateID
			for {
				mu.Lock()
				now := time.Now()
				if !now.Before(sweep) {
					for k, e := range seen {
						if e.done == nil && !now.Before(e.until) {
							delete(seen, k)
						}
					}
					sweep = now.Add(ttl)
				}
				if e := seen[id]; e != nil {
					if done := e.done; done != nil {
						mu.Unlock()
						select {
						case <-ctx.Done():
							return ctx.Err()
						case <-done:
							continue
						}
					}
					if now.Before(e.until) {
						mu.Unlock()
						return nil
					}
				}
				e := &entry{done: make(chan struct{})}
				seen[id] = e
				mu.Unlock()
				success := false
				defer func() {
					mu.Lock()
					defer mu.Unlock()
					close(e.done)
					e.done = nil
					if success {
						e.until = time.Now().Add(ttl)
						if save != nil {
							if err = save(seen); err != nil {
								delete(seen, id)
							}
						}
					} else {
						delete(seen, id)
					}
				}()
				err = next(ctx, u)
				success = err == nil
				return err
			}
		}
	}
}
