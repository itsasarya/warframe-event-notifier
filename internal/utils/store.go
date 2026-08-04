package utils

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

type JSONStore struct {
	Path string
}

func NewJSONStore(path string) *JSONStore {
	return &JSONStore{
		Path: path,
	}
}

// Load reads the JSON file.
// If the file doesn't exist, it returns an empty map.
func (s *JSONStore) Load() (map[string]time.Time, error) {
	data := make(map[string]time.Time)

	b, err := os.ReadFile(s.Path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return data, nil
		}
		return nil, err
	}

	if len(b) == 0 {
		return data, nil
	}

	if err := json.Unmarshal(b, &data); err != nil {
		return nil, err
	}

	return data, nil
}

// Save writes the cache atomically.
func (s *JSONStore) Save(data map[string]time.Time) error {
	dir := filepath.Dir(s.Path)

	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	tmp := s.Path + ".tmp"

	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}

	if err := os.WriteFile(tmp, b, 0644); err != nil {
		return err
	}

	return os.Rename(tmp, s.Path)
}
