//go:build darwin || linux

package agenttest

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"
)

const (
	ClaudeVersion = "9.8.7"
	CodexVersion  = "0.199.1"

	abandonFile     = "abandon"
	abandonedFile   = "abandoned"
	childrenFile    = "children"
	interruptedFile = "interrupted"
	loggedOutSuffix = ".loggedout"
	pause           = 10 * time.Millisecond
)

func Intercept() {
	switch filepath.Base(os.Args[0]) {
	case "claude":
		leave(runClaude(os.Args[1:]))
	case "codex":
		leave(runCodex(os.Args[1:]))
	}
}

func leave(code int) {
	syscall.Exit(code)
}

func Run(m *testing.M) int {
	Intercept()
	home, err := os.MkdirTemp("", "agent-home-")
	must(err)
	defer func() { _ = os.RemoveAll(home) }()
	for name, value := range map[string]string{
		"HOME": home, "XDG_CONFIG_HOME": filepath.Join(home, ".config"), "CLAUDE_CONFIG_DIR": "", "CODEX_HOME": "",
	} {
		must(os.Setenv(name, value))
	}
	return m.Run()
}

type Computer struct {
	Home     string
	Root     string
	Programs string
	t        *testing.T
}

func Install(t *testing.T) *Computer {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	computer := &Computer{
		Home:     filepath.Join(base, "home"),
		Root:     filepath.Join(base, "projects"),
		Programs: filepath.Join(base, "programs"),
		t:        t,
	}
	for _, directory := range []string{computer.Home, computer.Root, computer.Programs} {
		if err := os.MkdirAll(directory, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"claude", "codex"} {
		if err := os.Symlink(program, filepath.Join(computer.Programs, name)); err != nil {
			t.Fatal(err)
		}
	}
	return computer
}

func (c *Computer) Program(name string) string {
	return filepath.Join(c.Programs, name)
}

func (c *Computer) LogOut(program string) {
	c.t.Helper()
	if err := os.WriteFile(filepath.Join(c.Programs, program+loggedOutSuffix), nil, 0o600); err != nil {
		c.t.Fatal(err)
	}
}

func isLoggedOut() bool {
	folder, name := filepath.Split(os.Args[0])
	_, err := fs.Stat(os.DirFS(folder), name+loggedOutSuffix)
	return err == nil
}

func (c *Computer) Use() {
	c.t.Helper()
	c.t.Setenv("HOME", c.Home)
	c.t.Setenv("XDG_CONFIG_HOME", filepath.Join(c.Home, ".config"))
	c.t.Setenv("CLAUDE_CONFIG_DIR", "")
	c.t.Setenv("CODEX_HOME", "")
	c.t.Setenv("PATH", c.Programs+string(os.PathListSeparator)+"/usr/bin"+string(os.PathListSeparator)+"/bin")
}

func (c *Computer) Folder(name string) string {
	c.t.Helper()
	path := filepath.Join(c.Root, name)
	if err := os.MkdirAll(path, 0o700); err != nil {
		c.t.Fatal(err)
	}
	return path
}

func (c *Computer) Link(name, destination string) {
	c.t.Helper()
	if err := os.Symlink(destination, filepath.Join(c.Root, name)); err != nil {
		c.t.Fatal(err)
	}
}

func Used(t *testing.T, folder, tool string) bool {
	t.Helper()
	_, err := os.Stat(filepath.Join(folder, tool+".used"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	return err == nil
}

func Interrupt(t *testing.T, folder string) {
	t.Helper()
	give(t, folder, interruptedFile)
}

func Abandon(t *testing.T, folder string) {
	t.Helper()
	give(t, folder, abandonFile)
	until.True(t, "the parent of the escaped process ends", func() bool {
		_, err := os.Stat(filepath.Join(folder, abandonedFile))
		return err == nil
	})
}

func give(t *testing.T, folder, signal string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(folder, signal), nil, 0o600); err != nil {
		t.Fatal(err)
	}
}

func Children(t *testing.T, folder string) []int {
	t.Helper()
	var children []int
	until.True(t, "the agent starts its child processes", func() bool {
		recorded, err := fs.ReadFile(os.DirFS(folder), childrenFile)
		if err != nil {
			return false
		}
		children = nil
		for entry := range strings.FieldsSeq(string(recorded)) {
			id, err := strconv.Atoi(entry)
			if err != nil {
				t.Fatal(err)
			}
			children = append(children, id)
		}
		return true
	})
	return children
}

func WantEnded(t *testing.T, processes []int) {
	t.Helper()
	until.True(t, "every child process ends", func() bool { return !slices.ContainsFunc(processes, IsRunning) })
}
