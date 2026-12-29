//go:build darwin || linux

package tmux

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/node/executabletest"
)

const soon = 50 * time.Millisecond

func (k *Keeper) runsInstead(t *testing.T, script string) (folder string) {
	t.Helper()
	real, err := k.server.find(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	folder = t.TempDir()
	program := filepath.Join(folder, "tmux")
	whole := "#!/bin/sh\nfolder='" + folder + "'\nreal='" + real + "'\n" + script + "\nexec \"$real\" \"$@\"\n"
	if err := executabletest.WriteFile(program, []byte(whole), 0o700); err != nil {
		t.Fatal(err)
	}
	k.server.find = func(context.Context) (string, error) { return program, nil }
	return folder
}

func (k *Keeper) waitUntilNothingIsLate(t *testing.T) {
	t.Helper()
	until.True(t, "all late starts are over", func() bool { return k.late.Load() == 0 })
}

func shellThat(script string) Shell {
	return Shell{Name: uuid.NewString(), Path: "/bin/sh", Arguments: []string{"-sh", "-c", script}, Directory: "/", Environment: []string{"PATH=/usr/bin:/bin"}, Columns: 80, Rows: 24}
}

func TestATmuxThatHangsIsGivenUpInTime(t *testing.T) {
	t.Parallel()
	keeper := newKeeper(t, time.Hour)
	folder := keeper.runsInstead(t, `while [ ! -e "$folder/answers" ]; do sleep 0.1; done; exit 1`)
	for _, limit := range []time.Duration{soon, time.Hour} {
		keeper.startsWithin = limit
		answered := make(chan error, 1)
		go func() {
			_, err := keeper.Start(t.Context(), shellThat("sleep 600"))
			answered <- err
		}()
		if err := until.Received(t, answered); !errors.Is(err, errTooSlow) {
			t.Fatalf("a start that may take %v: %v", limit, err)
		}
	}
	if err := os.WriteFile(filepath.Join(folder, "answers"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	keeper.waitUntilNothingIsLate(t)
}

func TestAShellThatComesTooLateIsNotForgotten(t *testing.T) {
	t.Parallel()
	keeper := newKeeper(t, time.Hour)
	folder := keeper.runsInstead(t, `case "$*" in
*new-session*) while [ ! -e "$folder/answers" ]; do sleep 0.1; done;;
*" kill-session -t ="*) "$real" "$@" && : > "$folder/ended"; exit;;
esac`)
	keeper.startsWithin = soon
	if _, err := keeper.Start(t.Context(), shellThat("sleep 600")); !errors.Is(err, errTooSlow) {
		t.Fatalf("a slow start: %v", err)
	}
	if err := os.WriteFile(filepath.Join(folder, "answers"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	keeper.waitUntilNothingIsLate(t)
	if _, err := os.Stat(filepath.Join(folder, "ended")); err != nil {
		t.Fatalf("no late shell was ended: %v", err)
	}
	if held, err := keeper.Held(t.Context()); err != nil || len(held) > 0 {
		t.Fatalf("%d shells are left behind, %v", len(held), err)
	}
	keeper.startsWithin = until.Patience()
	opened, _ := keeper.script(t, "echo ready; sleep 600")
	read(t, opened).waitFor("ready")
}

func TestNothingOfTheOwnerReachesOurTmux(t *testing.T) {
	home := t.TempDir()
	hostile := []byte("set -g default-shell /usr/bin/false\nset -g exit-empty on\nset -g prefix C-a\nkill-server\n")
	for _, name := range []string{".tmux.conf", ".config/tmux/tmux.conf"} {
		path := filepath.Join(home, name)
		if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o700), os.WriteFile(path, hostile, 0o600)); err != nil {
			t.Fatal(err)
		}
	}
	for name, value := range map[string]string{
		"HOME": home, "XDG_CONFIG_HOME": filepath.Join(home, ".config"), "TMUX_TMPDIR": filepath.Join(home, "missing"),
		"TMUX": filepath.Join(home, "missing", "socket") + ",1,0", "TMUX_PANE": "%7",
	} {
		t.Setenv(name, value)
	}
	keepers := map[string]*Keeper{}
	for _, shell := range []string{"/bin/csh", "/bin/tcsh", "/bin/ksh", "/bin/dash", "/bin/bash", "/bin/zsh", "/usr/bin/false", "/nowhere/sh"} {
		t.Setenv("SHELL", shell)
		keeper := newKeeper(t, 2*time.Second)
		wanted := shellThat("echo ready; sleep 600")
		if _, err := exec.LookPath(shell); err == nil && filepath.Base(shell) != "false" {
			wanted.Path, wanted.Arguments[0] = shell, "-"+filepath.Base(shell)
		}
		opened, err := keeper.Start(t.Context(), wanted)
		if err != nil {
			t.Fatalf("%s: %v", shell, err)
		}
		read(t, opened).waitFor("ready")
		opened.Close()
		keepers[shell] = keeper
	}
	for shell, keeper := range keepers {
		until.True(t, shell+" ends without a node", func() bool {
			held, err := keeper.Held(t.Context())
			return err == nil && len(held) == 0
		})
	}
}
