package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tauweb/gotelegrambotapi/keyboard"
	"github.com/tauweb/gotelegrambotapi/models"
)

func renderTasks(tasks []task) (string, *models.InlineKeyboardMarkup) {
	var text strings.Builder
	text.WriteString("Your tasks\nAdd a task with /add Buy milk.\n")
	rows := make([][]*models.InlineKeyboardButton, 0, len(tasks))
	for i, t := range tasks {
		action, label, status := "done", "Done", "[ ]"
		if t.Done {
			action, label, status = "undo", "Undo", "[x]"
		}
		n := i + 1
		fmt.Fprintf(&text, "\n%d. %s %s", n, status, t.Text)
		rows = append(rows, keyboard.Row(
			keyboard.Callback(fmt.Sprintf("%d. %s", n, label), "todo:"+action+":"+t.ID),
			keyboard.Callback(fmt.Sprintf("%d. Delete", n), "todo:delete:"+t.ID),
		))
	}
	return text.String(), keyboard.Inline(rows...)
}

func changeTask(tasks []task, action, id string) ([]task, bool) {
	for i, t := range tasks {
		if t.ID != id {
			continue
		}
		next := append([]task(nil), tasks...)
		switch action {
		case "done", "undo":
			next[i].Done = action == "done"
		case "delete":
			next = append(next[:i], next[i+1:]...)
		default:
			return nil, false
		}
		return next, true
	}
	return nil, false
}

func loadTasks(path string) (map[int64][]task, error) {
	tasks := make(map[int64][]task)
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return tasks, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, fmt.Errorf("decode task file: %w", err)
	}
	if tasks == nil {
		tasks = make(map[int64][]task)
	}
	return tasks, nil
}

func (b *todoBot) save(userID int64, tasks []task) error {
	next := make(map[int64][]task, len(b.tasks)+1)
	for id, existing := range b.tasks {
		next[id] = existing
	}
	next[userID] = tasks
	file, err := os.CreateTemp(filepath.Dir(b.path), ".todo-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if err := errors.Join(json.NewEncoder(file).Encode(next), file.Close()); err != nil {
		return err
	}
	if err := os.Rename(file.Name(), b.path); err != nil {
		return err
	}
	b.tasks = next
	return nil
}
