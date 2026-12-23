package install

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type service struct {
	program   string
	arguments []string
}

type manager interface {
	apply(ctx context.Context, node service, say reporter) error
	forget(ctx context.Context, say reporter) error
	stop(ctx context.Context) error
}

type reporter func(format string, values ...any)

func (c Computer) node() service {
	return service{program: c.program(), arguments: []string{"node", "--settings", c.settingsFile()}}
}

func (c Computer) manager() (manager, error) {
	switch c.system {
	case "linux":
		return systemd{computer: c}, nil
	case "darwin":
		return launchd{computer: c}, nil
	case "windows":
		return taskScheduler{computer: c}, nil
	default:
		return nil, fmt.Errorf("tsyn cannot start a node by itself on %s", c.system)
	}
}

func writeDefinition(path string, content []byte) (changed bool, err error) {
	if isWritten(path, content) {
		return false, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), folderMode); err != nil {
		return false, fmt.Errorf("create the folder for %s: %w", filepath.Base(path), err)
	}
	if err := os.WriteFile(path, content, settingsMode); err != nil {
		return false, fmt.Errorf("write %s: %w", filepath.Base(path), err)
	}
	return true, nil
}

func isWritten(path string, content []byte) bool {
	file, err := openFile(path)
	if err != nil {
		return false
	}
	defer func() { _ = file.Close() }()
	present, err := io.ReadAll(file)
	return err == nil && bytes.Equal(present, content)
}

func removeFile(path string) error {
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove %s: %w", path, err)
	}
	return nil
}
