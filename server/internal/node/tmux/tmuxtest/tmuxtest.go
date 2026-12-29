package tmuxtest

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/node/tools"
	"github.com/xicko/tsynapse/server/internal/until"
)

const (
	Agent    = "claude"
	patience = 20 * time.Second
	pause    = 20 * time.Millisecond
)

type Computer struct {
	Name    string
	Folder  string
	program string
	t       testing.TB
}

func Intercept() {
	if filepath.Base(os.Args[0]) == Agent {
		time.Sleep(time.Hour)
		os.Exit(0)
	}
}

func New(t testing.TB) *Computer {
	t.Helper()
	program := installed(t)
	folder, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	computer := &Computer{Name: "tsynapse-test-" + uuid.NewString(), Folder: folder, program: program, t: t}
	t.Cleanup(func() {
		socket, err := computer.try("display-message", "-p", "#{socket_path}")
		if err != nil {
			return
		}
		_, _ = computer.try("kill-server")
		if filepath.Base(socket) == computer.Name {
			_ = os.Remove(socket)
		}
	})
	return computer
}

func StateFolder(t testing.TB) string {
	t.Helper()
	program := installed(t)
	if version, err := ask(program, []string{"tmux", "-V"}); err != nil || isOld(version) {
		t.Skipf("NOT TESTED: %q is older than 3.3, %v", version, err)
	}
	folder := filepath.Join("/tmp", "tsyn-test-"+uuid.NewString()[:8])
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = ask(program, []string{"tmux", "-S", filepath.Join(folder, "terminals", "tmux"), "kill-server"})
		_ = os.RemoveAll(folder)
	})
	return folder
}

func isOld(version string) bool {
	var major, minor int
	_, err := fmt.Sscanf(strings.TrimPrefix(strings.TrimPrefix(version, "tmux "), "next-"), "%d.%d", &major, &minor)
	return err == nil && (major < 3 || major == 3 && minor < 3)
}

func installed(t testing.TB) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("tmux does not run on Windows")
	}
	program, err := tools.Find(t.Context(), "tmux")
	if err != nil {
		t.Skip("NOT TESTED: tmux is not installed on this computer")
	}
	return program
}

func (c *Computer) try(arguments ...string) (string, error) {
	return ask(c.program, append([]string{"tmux", "-u", "-L", c.Name, "-f", os.DevNull}, arguments...))
}

func ask(program string, arguments []string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), patience)
	defer cancel()
	asked := exec.CommandContext(ctx, program)
	asked.Args = arguments
	asked.Env = slices.DeleteFunc(os.Environ(), func(entry string) bool { return strings.HasPrefix(entry, "TMUX") })
	output, err := asked.CombinedOutput()
	return strings.TrimSuffix(string(output), "\n"), err
}

func (c *Computer) Run(arguments ...string) string {
	c.t.Helper()
	output, err := c.try(arguments...)
	if err != nil {
		c.t.Fatalf("tmux %q: %v, %s", arguments, err, output)
	}
	return output
}

func (c *Computer) WaitForFolders() {
	c.t.Helper()
	until.True(c.t, "every window is in its folder", func() bool {
		return !strings.Contains(c.Run("list-panes", "-a", "-F", "#{==:#{pane_current_path},#{pane_start_path}}"), "0")
	})
}

func (c *Computer) Session(name string, command ...string) string {
	c.t.Helper()
	return c.Run(append([]string{"new-session", "-d", "-x", "120", "-y", "40", "-P", "-F", "#{session_id}", "-s", name, "-c", c.Folder}, command...)...)
}

func (c *Computer) Show(target, format string) string {
	c.t.Helper()
	return c.Run("display-message", "-p", "-t", target, format)
}

func (c *Computer) InstallAgent() string {
	c.t.Helper()
	itself, err := os.Executable()
	if err != nil {
		c.t.Fatal(err)
	}
	versions, programs := filepath.Join(c.Folder, "share", Agent, "versions"), filepath.Join(c.Folder, "bin")
	for _, folder := range []string{versions, programs} {
		if err := os.MkdirAll(folder, 0o700); err != nil {
			c.t.Fatal(err)
		}
	}
	version, called := filepath.Join(versions, "2.1.0"), filepath.Join(programs, Agent)
	if err := os.Link(itself, version); err != nil {
		if err := os.Symlink(itself, version); err != nil {
			c.t.Fatal(err)
		}
	}
	if err := os.Symlink(version, called); err != nil {
		c.t.Fatal(err)
	}
	return called
}
