package bot

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/tauweb/gotelegrambotapi/models"
)

// IncomingAlbum contains messages in ascending message ID order.
type IncomingAlbum struct {
	ID       string
	messages []*models.Message
}

func (a IncomingAlbum) Messages() []*models.Message { return a.messages }

// Caption returns the first non-empty caption in message order.
func (a IncomingAlbum) Caption() string {
	for _, m := range a.messages {
		if m.Caption != nil && *m.Caption != "" {
			return *m.Caption
		}
	}
	return ""
}

type AlbumsOptions struct {
	Timeout time.Duration
	// OnAlbum runs serially. Do not wait for Shutdown from the callback.
	OnAlbum func(IncomingAlbum) error
}

// AlbumCollector drains idle albums in the background. Always call Shutdown.
type AlbumCollector struct {
	mu         sync.Mutex
	closed     bool
	groups     Albums
	stop, done chan struct{}
	err        error
}

// NewAlbumCollector starts a collector with a default quiet period of two seconds.
func NewAlbumCollector(opts AlbumsOptions) (*AlbumCollector, error) {
	if opts.Timeout < 0 || opts.OnAlbum == nil {
		return nil, errors.New("bot: invalid album collector options")
	}
	if opts.Timeout == 0 {
		opts.Timeout = 2 * time.Second
	}
	c := &AlbumCollector{stop: make(chan struct{}), done: make(chan struct{})}
	go c.run(opts)
	return c, nil
}

// Add accepts an album message until shutdown begins. Do not mutate it afterwards.
func (c *AlbumCollector) Add(m *models.Message) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return !c.closed && c.groups.Add(m)
}

func (c *AlbumCollector) run(opts AlbumsOptions) {
	defer close(c.done)
	ticker := time.NewTicker(max(time.Millisecond, opts.Timeout/4))
	defer ticker.Stop()
	flush := func(quiet time.Duration) {
		for _, ms := range c.groups.Drain(quiet) {
			sort.Slice(ms, func(i, j int) bool { return ms[i].MessageID < ms[j].MessageID })
			if err := opts.OnAlbum(IncomingAlbum{ID: *ms[0].MediaGroupID, messages: ms}); err != nil && c.err == nil {
				c.err = err
			}
		}
	}
	for {
		select {
		case <-ticker.C:
			flush(opts.Timeout)
		case <-c.stop:
			flush(0)
			return
		}
	}
}

// Shutdown flushes pending groups and returns the first callback error.
// Cancellation stops waiting while the final flush continues.
func (c *AlbumCollector) Shutdown(ctx context.Context) error {
	c.mu.Lock()
	if !c.closed {
		c.closed = true
		close(c.stop)
	}
	c.mu.Unlock()
	select {
	case <-c.done:
		return c.err
	case <-ctx.Done():
		return ctx.Err()
	}
}
