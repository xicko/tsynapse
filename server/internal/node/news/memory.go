package news

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
)

type memory struct {
	path  string
	saved map[topic]string
}

func openMemory(path string) (*memory, error) {
	opened := &memory{path: path}
	if path == "" {
		return opened, nil
	}
	content, err := os.ReadFile(filepath.Clean(path))
	if errors.Is(err, fs.ErrNotExist) {
		return opened, nil
	}
	if err != nil {
		return opened, fmt.Errorf("read what was shown before: %w", err)
	}
	if err := json.Unmarshal(content, &opened.saved); err != nil {
		opened.saved = nil
		return opened, fmt.Errorf("read what was shown before: %w", err)
	}
	return opened, nil
}

func (m *memory) save(latest map[topic]string) error {
	if m.path == "" || maps.Equal(m.saved, latest) {
		return nil
	}
	content, err := json.Marshal(latest)
	if err != nil {
		return fmt.Errorf("remember what was shown: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(m.path), 0o700); err != nil {
		return fmt.Errorf("remember what was shown: %w", err)
	}
	unfinished := m.path + ".new"
	if err := os.WriteFile(unfinished, content, 0o600); err != nil {
		return fmt.Errorf("remember what was shown: %w", err)
	}
	if err := os.Rename(unfinished, m.path); err != nil {
		return fmt.Errorf("remember what was shown: %w", err)
	}
	m.saved = maps.Clone(latest)
	return nil
}
