package dockertest

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type Docker struct {
	Path  string
	state *os.Root
	t     *testing.T
}

func New(t *testing.T) *Docker {
	t.Helper()
	_, source, _, found := runtime.Caller(0)
	if !found {
		t.Fatal("find the fake docker")
	}
	directory := t.TempDir()
	path := filepath.Join(directory, "docker")
	if err := os.Symlink(filepath.Join(filepath.Dir(source), "fake", "docker.sh"), path); err != nil {
		t.Fatal(err)
	}
	state, err := os.OpenRoot(directory)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = state.Close() })
	return &Docker{Path: path, state: state, t: t}
}

func (d *Docker) Set(name, content string) {
	d.t.Helper()
	if err := d.state.WriteFile(name, []byte(content), 0o600); err != nil {
		d.t.Fatal(err)
	}
}

func (d *Docker) Clear(name string) {
	d.t.Helper()
	if err := d.state.Remove(name); err != nil {
		d.t.Fatal(err)
	}
}

func (d *Docker) Read(name string) string {
	d.t.Helper()
	content, err := d.state.ReadFile(name)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		d.t.Fatal(err)
	}
	return string(content)
}

func (d *Docker) Calls(command string) []string {
	d.t.Helper()
	var calls []string
	for call := range strings.Lines(d.Read("calls")) {
		if strings.HasPrefix(call, command+" ") {
			calls = append(calls, strings.TrimSuffix(call, "\n"))
		}
	}
	return calls
}

func (d *Docker) Running() int {
	d.t.Helper()
	files, err := fs.Glob(d.state.FS(), "running-*")
	if err != nil {
		d.t.Fatal(err)
	}
	return len(files)
}
