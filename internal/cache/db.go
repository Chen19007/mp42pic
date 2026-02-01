package cache

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

type DB struct {
	Entries map[string]Entry `json:"entries"`
	mu      sync.Mutex       `json:"-"`
}

func LoadDB(path string) (*DB, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return &DB{Entries: map[string]Entry{}}, nil
		}
		return nil, err
	}
	var d DB
	if err := json.Unmarshal(b, &d); err != nil {
		return nil, err
	}
	if d.Entries == nil {
		d.Entries = map[string]Entry{}
	}
	return &d, nil
}

func (d *DB) Save(path string) error {
	b, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

func (d *DB) Get(key string) (Entry, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	e, ok := d.Entries[key]
	return e, ok
}

func (d *DB) Set(key string, e Entry) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.Entries[key] = e
}
