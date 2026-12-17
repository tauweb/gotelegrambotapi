package fsm

import (
	"encoding/json"
	"errors"
	"os"
	"sync"

	"github.com/tauweb/gotelegrambotapi/internal/snapshot"
)

type Store interface {
	Load(Key) (string, error)
	CompareAndSwap(Key, string, string) (bool, error)
}

func (m *Memory) Load(k Key) (string, error)                      { return m.State(k), nil }
func (m *Memory) CompareAndSwap(k Key, a, b string) (bool, error) { return m.Transition(k, a, b), nil }

// File stores one JSON snapshot. Use a single instance per path.
type File struct {
	mu     sync.Mutex
	path   string
	states map[Key]string
}
type record struct {
	Key   Key
	State string
}

func Open(path string) (*File, error) {
	if path == "" {
		return nil, errors.New("fsm: empty path")
	}
	f := &File{path: path, states: map[Key]string{}}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return f, nil
	}
	if err != nil {
		return nil, err
	}
	var rows []record
	if err = json.Unmarshal(data, &rows); err != nil {
		return nil, err
	}
	if rows == nil {
		return nil, errors.New("fsm: invalid snapshot")
	}
	for _, r := range rows {
		if r.State == "" || f.states[r.Key] != "" {
			return nil, errors.New("fsm: invalid record")
		}
		f.states[r.Key] = r.State
	}
	return f, nil
}
func (f *File) Load(k Key) (string, error) { f.mu.Lock(); defer f.mu.Unlock(); return f.states[k], nil }
func (f *File) CompareAndSwap(k Key, a, b string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.states[k] != a {
		return false, nil
	}
	rows := make([]record, 0, len(f.states)+1)
	for key, v := range f.states {
		if key != k {
			rows = append(rows, record{key, v})
		}
	}
	if b != "" {
		rows = append(rows, record{k, b})
	}
	if err := snapshot.Save(f.path, rows); err != nil {
		return false, err
	}
	if b == "" {
		delete(f.states, k)
	} else {
		f.states[k] = b
	}
	return true, nil
}
