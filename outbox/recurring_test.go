package outbox

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCancelBehindBusyWorker(t *testing.T) {
	q, _ := New(1, 0)
	release, active := make(chan struct{}), make(chan struct{})
	defer q.Shutdown(context.Background())
	defer close(release)
	q.Submit(context.Background(), 0, func(context.Context) error { close(active); <-release; return nil })
	<-active
	s, _ := OpenSchedule("")
	if err := s.Add(Task{ID: "pending", At: time.Now()}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- s.Run(ctx, q, func(context.Context, Task) error { t.Error("canceled job ran"); return nil }, func(Task, error) {})
	}()
	deadline := time.After(2 * time.Second)
	for {
		q.mu.Lock()
		queued := len(q.pending) > 0
		q.mu.Unlock()
		if queued {
			break
		}
		select {
		case <-deadline:
			t.Fatal("job not queued")
		case <-time.After(time.Millisecond):
		}
	}
	cancel()
	select {
	case err := <-done:
		if err != context.Canceled {
			t.Fatal(err)
		}
	case <-deadline:
		t.Fatal("Run blocked on busy worker")
	}
	if _, ok := s.Get("pending"); !ok {
		t.Fatal("unstarted task lost")
	}
}

func TestScheduleRestore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "jobs.json")
	s, err := OpenSchedule(path)
	if err != nil {
		t.Fatal(err)
	}
	at := time.Now().UTC().Add(-10*time.Hour - time.Minute)
	repeat := Task{ID: "repeat", At: at, Every: time.Hour, Priority: 2, Payload: "hello"}
	for _, task := range []Task{repeat, {ID: "once", At: at}, {ID: "remove", At: at}} {
		if err := s.Add(task); err != nil {
			t.Fatal(err)
		}
	}
	if s.Add(repeat) == nil {
		t.Fatal("duplicate ID")
	}
	if err := s.Cancel("remove"); err != nil {
		t.Fatal(err)
	}
	s, err = OpenSchedule(path)
	if err != nil {
		t.Fatal(err)
	}
	q, _ := New(1, 0)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	defer q.Shutdown(context.Background())
	var sent []string
	var reported int
	fail := errors.New("send failed")
	err = s.Run(ctx, q, func(_ context.Context, task Task) error {
		sent = append(sent, task.ID)
		if task.ID == "repeat" {
			return fail
		}
		cancel()
		return nil
	}, func(task Task, e error) {
		if task != repeat || e != fail {
			t.Fatal(task, e)
		}
		reported++
	})
	if !errors.Is(err, context.Canceled) || reported != 1 || len(sent) != 2 || sent[0] != "repeat" || sent[1] != "once" {
		t.Fatal(err, reported, sent)
	}
	restored, err := OpenSchedule(path)
	if err != nil {
		t.Fatal(err)
	}
	next, ok := restored.Get("repeat")
	if !ok || !next.At.Equal(at.Add(11*time.Hour)) || len(restored.tasks) != 1 {
		t.Fatal(next)
	}
}

func TestScheduleWakeAndCancel(t *testing.T) {
	s, _ := OpenSchedule("")
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	q, _ := New(2, 0)
	defer q.Shutdown(context.Background())
	done := make(chan error, 1)
	fired := make(chan time.Time, 2)
	go func() {
		done <- s.Run(ctx, q, func(context.Context, Task) error {
			fired <- time.Now()
			if err := s.Cancel("tick"); err != nil {
				t.Error(err)
			}
			cancel()
			return nil
		}, func(_ Task, e error) { t.Error(e) })
	}()
	at := time.Now().Add(15 * time.Millisecond)
	if err := s.Add(Task{ID: "tick", At: at, Every: time.Second}); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != context.Canceled {
		t.Fatal(err)
	}
	if len(fired) != 1 || (<-fired).Before(at) {
		t.Fatal("unexpected firing")
	}
	if _, ok := s.Get("tick"); ok {
		t.Fatal("still scheduled")
	}
}

func TestScheduleStorageErrors(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenSchedule(filepath.Join(dir, "missing", "tasks"))
	if err != nil {
		t.Fatal(err)
	}
	if s.Add(Task{ID: "a", At: time.Now()}) == nil {
		t.Fatal("write succeeded")
	}
	if _, ok := s.Get("a"); ok {
		t.Fatal("failed write changed state")
	}
	path := filepath.Join(dir, "bad")
	if err := os.WriteFile(path, []byte(`{"a":null}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenSchedule(path); err == nil {
		t.Fatal("invalid schedule accepted")
	}
}
