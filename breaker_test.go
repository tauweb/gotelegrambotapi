package gotelegrambotapi

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestBreakerProbe(t *testing.T) {
	b, err := NewCircuitBreaker(2, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	status, calls := 503, 0
	c, err := New(Config{Token: "1:test", Breaker: b, HTTPClient: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(`{"ok":true,"result":true}`))}, nil
	})}})
	if err != nil {
		t.Fatal(err)
	}
	call := func() error { return c.Call(context.Background(), "test", nil, nil) }
	if call() == nil || call() == nil || !errors.Is(call(), ErrCircuitOpen) || calls != 2 {
		t.Fatal(calls)
	}
	b.until = time.Now().Add(-time.Second)
	g, ok := b.admit()
	if !ok {
		t.Fatal("missing probe")
	}
	if call() != ErrCircuitOpen {
		t.Fatal("concurrent probe")
	}
	b.finish(g, context.Canceled, 0, nil)
	status = 200
	if call() != nil || call() != nil || calls != 4 {
		t.Fatal("recovery", calls)
	}
}

func TestResponseLimit(t *testing.T) {
	body := `{"ok":true,"result":true}`
	for _, length := range []int64{-1, int64(len(body))} {
		for _, limit := range []int64{int64(len(body)), int64(len(body) - 1)} {
			c, err := New(Config{Token: "1:test", MaxResponseBytes: limit, HTTPClient: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: 200, ContentLength: length, Body: io.NopCloser(strings.NewReader(body))}, nil
			})}})
			if err != nil {
				t.Fatal(err)
			}
			err = c.Call(context.Background(), "test", nil, nil)
			if limit == int64(len(body)) && err != nil || limit < int64(len(body)) && !errors.Is(err, ErrResponseTooLarge) {
				t.Fatal(limit, length, err)
			}
		}
	}
}
