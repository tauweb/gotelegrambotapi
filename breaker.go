package gotelegrambotapi

import (
	"errors"
	"sync"
	"time"
)

var ErrResponseTooLarge = errors.New("telegrambotapi: response exceeds configured limit")
var ErrCircuitOpen = errors.New("telegrambotapi: circuit open")

// CircuitBreaker admits one probe after cooldown. Use NewCircuitBreaker.
type CircuitBreaker struct {
	mu                  sync.Mutex
	threshold, failures int
	cooldown            time.Duration
	until               time.Time
	probing             bool
	generation          uint64
}

func NewCircuitBreaker(threshold int, cooldown time.Duration) (*CircuitBreaker, error) {
	if threshold < 1 || cooldown <= 0 {
		return nil, errors.New("telegrambotapi: invalid breaker settings")
	}
	return &CircuitBreaker{threshold: threshold, cooldown: cooldown}, nil
}

func (b *CircuitBreaker) admit() (uint64, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.until.IsZero() {
		if b.probing || time.Now().Before(b.until) {
			return 0, false
		}
		b.probing = true
	}
	return b.generation, true
}

func (b *CircuitBreaker) finish(g uint64, canceled error, status int, err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if g != b.generation {
		return
	}
	b.probing = false
	if canceled != nil {
		return
	}
	var transport *TransportError
	if status >= 500 || errors.As(err, &transport) {
		b.failures++
		if b.failures >= b.threshold {
			b.until = time.Now().Add(b.cooldown)
			b.generation++
		}
		return
	}
	b.failures = 0
	b.until = time.Time{}
}
