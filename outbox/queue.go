// Package outbox provides a bounded, in-memory priority queue for sends.
package outbox

import (
	"container/heap"
	"context"
	"errors"
	"sync"
	"time"

	"github.com/tauweb/gotelegrambotapi/ratelimit"
)

var ErrFull = errors.New("outbox: full")
var ErrClosed = errors.New("outbox: closed")
var ErrPanic = errors.New("outbox: send panicked")

type job struct {
	priority int
	seq      uint64
	ctx      context.Context
	send     func(context.Context) error
	result   chan error
}

type jobs []*job

func (q jobs) Len() int { return len(q) }
func (q jobs) Less(i, j int) bool {
	if q[i].priority == q[j].priority {
		return q[i].seq < q[j].seq
	}
	return q[i].priority > q[j].priority
}
func (q jobs) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *jobs) Push(x any)   { *q = append(*q, x.(*job)) }
func (q *jobs) Pop() any {
	a := *q
	i := len(a) - 1
	j := a[i]
	a[i] = nil
	*q = a[:i]
	return j
}

// Queue runs one send at a time. Create with New and call Shutdown on exit.
type Queue struct {
	mu       sync.Mutex
	ready    *sync.Cond
	pending  jobs
	capacity int
	seq      uint64
	closed   bool
	done     chan struct{}
	limiter  ratelimit.Limiter
}

func New(capacity int, interval time.Duration) (*Queue, error) {
	if capacity < 1 || interval < 0 {
		return nil, errors.New("outbox: invalid capacity or interval")
	}
	q := &Queue{capacity: capacity, done: make(chan struct{}), limiter: ratelimit.Limiter{Interval: interval}}
	q.ready = sync.NewCond(&q.mu)
	go q.run()
	return q, nil
}

// Submit never waits for space. Higher priority runs first among pending
// jobs. The supplied context must remain valid until the send completes.
func (q *Queue) Submit(ctx context.Context, priority int, send func(context.Context) error) (<-chan error, error) {
	if send == nil {
		return nil, errors.New("outbox: nil send")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed {
		return nil, ErrClosed
	}
	if len(q.pending) >= q.capacity {
		return nil, ErrFull
	}
	q.seq++
	j := &job{priority: priority, seq: q.seq, ctx: ctx, send: send, result: make(chan error, 1)}
	heap.Push(&q.pending, j)
	q.ready.Signal()
	return j.result, nil
}

func (q *Queue) run() {
	defer close(q.done)
	for {
		q.mu.Lock()
		for len(q.pending) == 0 && !q.closed {
			q.ready.Wait()
		}
		if len(q.pending) == 0 {
			q.mu.Unlock()
			return
		}
		j := heap.Pop(&q.pending).(*job)
		q.mu.Unlock()
		j.result <- q.execute(j)
		close(j.result)
	}
}
func (q *Queue) execute(j *job) (err error) {
	defer func() {
		if recover() != nil {
			err = ErrPanic
		}
	}()
	if err = q.limiter.Wait(j.ctx); err != nil {
		return err
	}
	return j.send(j.ctx)
}

// Shutdown stops admission and waits for accepted jobs. A timeout stops
// waiting only. Cancel job contexts separately to abort pending sends.
func (q *Queue) Shutdown(ctx context.Context) error {
	q.mu.Lock()
	q.closed = true
	q.ready.Signal()
	q.mu.Unlock()
	select {
	case <-q.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
