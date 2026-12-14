package main

import (
	"path/filepath"
	"testing"
)

func TestTaskLifecycle(t *testing.T) {
	b := todoBot{path: filepath.Join(t.TempDir(), "tasks.json"), tasks: make(map[int64][]task)}
	original := []task{{ID: "one", Text: "Buy milk"}}
	if err := b.save(1, original); err != nil {
		t.Fatal(err)
	}
	if _, ok := changeTask(b.tasks[2], "done", "one"); ok {
		t.Fatal("another user must not be able to change the task")
	}
	done, ok := changeTask(b.tasks[1], "done", "one")
	if !ok || !done[0].Done || original[0].Done {
		t.Fatal("completion must update a copy of the task")
	}
	if err := b.save(1, done); err != nil {
		t.Fatal(err)
	}
	loaded, err := loadTasks(b.path)
	if err != nil || len(loaded[1]) != 1 || !loaded[1][0].Done {
		t.Fatalf("completion not restored: %v, %v", loaded, err)
	}
	open, ok := changeTask(loaded[1], "undo", "one")
	if !ok || open[0].Done {
		t.Fatal("undo must reopen the task")
	}
	empty, ok := changeTask(open, "delete", "one")
	if !ok || len(empty) != 0 {
		t.Fatal("delete must remove the task")
	}
}
