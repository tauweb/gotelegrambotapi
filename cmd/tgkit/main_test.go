package main

import (
	"os"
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

func TestInitShort(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "mybot")
	if err := run([]string{"init", dir}); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"go.mod", "main.go", "main_test.go", "handlers/start.go", "handlers/help.go", "locales/en.json", "locales/es.json", ".env.example", ".env", ".gitignore", "Dockerfile", ".dockerignore", "README.md"} {
		if _, err := os.Stat(filepath.Join(dir, path)); err != nil {
			t.Fatal(err)
		}
	}
}
