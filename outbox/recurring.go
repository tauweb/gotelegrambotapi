package outbox

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/tauweb/gotelegrambotapi/internal/snapshot"
)

// Task is a named send. Every is a fixed interval; zero means one-shot.
// Payload is application-defined, e.g. a JSON-encoded chat ID and text.
type Task struct {
	ID       string
	At       time.Time
	Every    time.Duration
	Priority int
	Payload  string
}

func (t Task) valid() bool {
	return t.ID != "" && utf8.ValidString(t.ID) && utf8.ValidString(t.Payload) && !t.At.IsZero() && t.Every >= 0
}

// Schedule is a single-process schedule. Use one instance per file.
type Schedule struct {
	mu      sync.Mutex
	path    string
	tasks   map[string]*Task
	wake    chan struct{}
	running bool
}

// OpenSchedule restores an existing file or starts empty. An empty path
// selects memory-only operation.
func OpenSchedule(path string) (*Schedule, error) {
	s := &Schedule{path: path, tasks: make(map[string]*Task), wake: make(chan struct{}, 1)}
	if path == "" {
		return s, nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(data, &s.tasks); err != nil {
		return nil, err
	}
	if s.tasks == nil {
		return nil, errors.New("outbox: invalid schedule")
	}
	for id, t := range s.tasks {
		if t == nil || !t.valid() || t.ID != id {
			return nil, errors.New("outbox: invalid saved task")
		}
	}
	return s, nil
}

func (s *Schedule) commit(id string, t *Task) error {
	next := maps.Clone(s.tasks)
	if t == nil {
		delete(next, id)
	} else {
		next[id] = t
	}
	if s.path != "" {
		if err := snapshot.Save(s.path, next); err != nil {
			return err
		}
	}
	s.tasks = next
	select {
	case s.wake <- struct{}{}:
	default:
	}
	return nil
}

// Add persists a task before making it available to Run.
func (s *Schedule) Add(t Task) error {
	if !t.valid() {
		return errors.New("outbox: invalid task")
	}
	t.At = t.At.UTC()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.tasks[t.ID] != nil {
		return errors.New("outbox: duplicate task ID")
	}
	return s.commit(t.ID, &t)
}

// Cancel removes future occurrences, without interrupting an active handler.
func (s *Schedule) Cancel(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.tasks[id] == nil {
		return nil
	}
	return s.commit(id, nil)
}

// Get returns the next unclaimed occurrence.
func (s *Schedule) Get(id string) (Task, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if t := s.tasks[id]; t != nil {
		return *t, true
	}
	return Task{}, false
}

func (s *Schedule) next(now time.Time) *Task {
	s.mu.Lock()
	defer s.mu.Unlock()
	var best *Task
	for _, t := range s.tasks {
		if best == nil {
			best = t
			continue
		}
		if !t.At.After(now) && !best.At.After(now) && t.Priority != best.Priority {
			if t.Priority > best.Priority {
				best = t
			}
			continue
		}
		if t.At.Before(best.At) || t.At.Equal(best.At) && t.ID < best.ID {
			best = t
		}
	}
	return best
}

// Compare identity to prevent canceled and re-added IDs from running stale work.
func (s *Schedule) claim(t *Task, now time.Time) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.tasks[t.ID] != t || now.Before(t.At) {
		return false, nil
	}
	var next *Task
	if t.Every > 0 {
		n := *t
		n.At = now.UTC().Add(t.Every - now.Sub(t.At)%t.Every)
		next = &n
	}
	if err := s.commit(t.ID, next); err != nil {
		return false, err
	}
	return true, nil
}

// Run dispatches serially through q. Missed intervals coalesce. An occurrence
// is consumed before send, even on failure. report receives handler errors.
// Cancel ctx and wait for Run to return before shutting down q.
func (s *Schedule) Run(ctx context.Context, q *Queue, send func(context.Context, Task) error, report func(Task, error)) error {
	if q == nil || send == nil || report == nil {
		return errors.New("outbox: missing queue, handler or error reporter")
	}
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return errors.New("outbox: schedule already running")
	}
	s.running = true
	s.mu.Unlock()
	defer func() { s.mu.Lock(); s.running = false; s.mu.Unlock() }()
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		t := s.next(time.Now())
		if t == nil || time.Until(t.At) > 0 {
			var timer *time.Timer
			var tick <-chan time.Time
			if t != nil {
				timer = time.NewTimer(time.Until(t.At))
				tick = timer.C
			}
			select {
			case <-ctx.Done():
			case <-s.wake:
			case <-tick:
			}
			if timer != nil {
				timer.Stop()
			}
			continue
		}
		started := false
		// Cancellation may abandon queued work, but must join an active send.
		var taken atomic.Bool
		result, err := q.Submit(ctx, t.Priority, func(jobCtx context.Context) error {
			if !taken.CompareAndSwap(false, true) {
				return context.Canceled
			}
			if err := jobCtx.Err(); err != nil {
				return err
			}
			ok, err := s.claim(t, time.Now())
			if err != nil || !ok {
				return err
			}
			started = true
			return send(jobCtx, *t)
		})
		if errors.Is(err, ErrFull) {
			select {
			case <-ctx.Done():
			case <-time.After(100 * time.Millisecond):
			}
			continue
		}
		if err != nil {
			return err
		}
		select {
		case err = <-result:
		case <-ctx.Done():
			if taken.CompareAndSwap(false, true) {
				return ctx.Err()
			}
			err = <-result
		}
		if err != nil {
			if !started {
				return err
			}
			report(*t, err)
		}
	}
}
