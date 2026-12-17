package main

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestInit(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "new")
	args := []string{"init", dir, "../.."}
	if err := run(args); err != nil {
		t.Fatal(err)
	}
	if run(args) == nil {
		t.Fatal("existing project overwritten")
	}
	cmd := exec.Command("go", "test", ".")
	cmd.Dir = dir
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(string(b), err)
	}
	t.Setenv("BOT_TOKEN", "1:test")
	if err := run([]string{"doctor"}); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BOT_TOKEN", "")
	if run([]string{"doctor"}) == nil {
		t.Fatal("missing token accepted")
	}
}
