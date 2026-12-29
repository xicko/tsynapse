//go:build darwin || linux

package tools

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/executabletest"
	"github.com/xicko/tsynapse/server/internal/until"
)

const tool = "tsynapse-test-tool"

func place(t *testing.T, folder string) string {
	t.Helper()
	return script(t, folder, tool, "exit 0")
}

func script(t *testing.T, folder, name, content string) string {
	t.Helper()
	if err := os.MkdirAll(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(folder, name)
	if err := executabletest.WriteFile(path, []byte("#!/bin/sh\n"+content+"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	return path
}

func neverAsk(t *testing.T) func(context.Context) []string {
	return func(context.Context) []string {
		t.Error("the login shell was asked")
		return nil
	}
}

func noVariable(string) string { return "" }

func wantFound(t *testing.T, finder *finder, name, want string) {
	t.Helper()
	found, err := finder.find(t.Context(), name)
	if found != want || (err == nil) != (want != "") {
		t.Fatalf("find(%s) = %q, %v, want %q", name, found, err, want)
	}
}

func TestToolsAreFoundWhereTheirInstallersPutThem(t *testing.T) {
	for system, folder := range map[string]string{
		"darwin":  "Library/Android/sdk/platform-tools",
		"linux":   "Android/Sdk/platform-tools",
		"windows": "AppData/Local/Android/Sdk/platform-tools",
	} {
		home := t.TempDir()
		finder := newFinder(home, system, noVariable, neverAsk(t))
		path := place(t, filepath.Join(home, folder))
		wantFound(t, finder, tool, path)
		wantFound(t, finder, tool, place(t, filepath.Join(home, ".local/bin")))
	}
}

func TestAnSDKThatIsNamedComesFirst(t *testing.T) {
	home, sdk := t.TempDir(), t.TempDir()
	place(t, filepath.Join(home, ".local/bin"))
	named := place(t, filepath.Join(sdk, "platform-tools"))
	finder := newFinder(home, "linux", func(name string) string {
		return map[string]string{"ANDROID_HOME": "relative", "ANDROID_SDK_ROOT": sdk}[name]
	}, neverAsk(t))
	wantFound(t, finder, tool, named)
}

func TestThePathOfTheNodeWins(t *testing.T) {
	home, first := t.TempDir(), t.TempDir()
	place(t, filepath.Join(home, ".local/bin"))
	t.Setenv("PATH", first)
	wantFound(t, newFinder(home, "linux", noVariable, neverAsk(t)), tool, place(t, first))
}

func TestAnExplicitPathIsNotReplaced(t *testing.T) {
	home := t.TempDir()
	finder := newFinder(home, "linux", noVariable, neverAsk(t))
	place(t, filepath.Join(home, ".local/bin"))
	elsewhere := place(t, t.TempDir())
	wantFound(t, finder, elsewhere, elsewhere)
	wantFound(t, finder, filepath.Join(t.TempDir(), tool), "")
}

func TestAToolThatMovedIsFoundAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		versions := t.TempDir()
		current := filepath.Join(versions, "22.1.0/bin")
		asked := 0
		finder := newFinder("", "linux", noVariable, func(context.Context) []string {
			asked++
			return []string{current}
		})
		wantFound(t, finder, tool, "")
		old := place(t, current)
		wantFound(t, finder, tool, old)
		if err := os.Remove(old); err != nil {
			t.Fatal(err)
		}
		current = filepath.Join(versions, "22.2.0/bin")
		moved := place(t, current)
		until.StillAfter(askSoonerAfter)
		wantFound(t, finder, tool, moved)
		if asked != 2 {
			t.Fatalf("the shell was asked %d times", asked)
		}
		if !slices.Contains(finder.known(), current) {
			t.Fatalf("folders = %q, want the one of the shell too", finder.known())
		}
		for range 125 {
			wantFound(t, finder, "tsynapse-no-such-tool", "")
			until.StillAfter(time.Minute)
		}
		if asked != 4 {
			t.Fatalf("the shell was asked %d times in two hours", asked)
		}
	})
}

func TestTheLoginShellTellsItsPath(t *testing.T) {
	t.Setenv("TSYN_HUB_URL", "http://hub.test")
	for name, test := range map[string]struct {
		content string
		want    []string
	}{
		"with a banner":       {"echo Welcome; echo PATH=/wrong; export PATH=/tools/bin:relative:/usr/bin; eval \"$4\"; echo Bye", []string{"/tools/bin", "/usr/bin"}},
		"without an answer":   {"echo Welcome; exit 1", nil},
		"that ends too early": {"echo " + mark + "; echo PATH=/half", nil},
		"that says too much":  {"while :; do echo yyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyy; done", nil},
		"with our settings":   {"export PATH=/usr/bin:/settings$TSYN_HUB_URL; eval \"$4\"", []string{"/usr/bin", "/settings"}},
	} {
		t.Run(name, func(t *testing.T) {
			shell := script(t, t.TempDir(), "shell", test.content)
			if found := askShell(t.Context(), shell); !slices.Equal(found, test.want) {
				t.Fatalf("askShell() = %q, want %q", found, test.want)
			}
		})
	}
}

func TestAShellThatNeverAnswersIsEnded(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	shell := script(t, folder, "shell", "sleep 60 & echo $! > "+filepath.Join(folder, "child")+"; wait")
	ctx, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
	defer cancel()
	started := time.Now()
	if found := askShell(ctx, shell); len(found) != 0 {
		t.Fatalf("askShell() = %q", found)
	}
	if waited := time.Since(started); waited > 5*time.Second {
		t.Fatalf("waited %v", waited)
	}
}

func TestTheShellOfThisAccountAnswers(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if folders := askLoginShell(t.Context()); len(folders) == 0 {
		t.Skip("the account that runs this test has no shell")
	}
}

func TestAllToolsWithANameAreFoundOnce(t *testing.T) {
	home, onPath, elsewhere := t.TempDir(), t.TempDir(), t.TempDir()
	first := place(t, onPath)
	second := place(t, filepath.Join(home, ".local/bin"))
	third := place(t, elsewhere)
	if err := os.MkdirAll(filepath.Join(home, "bin"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(first, filepath.Join(home, "bin", tool)); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", onPath)
	finder := newFinder(home, "linux", noVariable, neverAsk(t))
	if found := finder.findAll(t.Context(), []string{tool}, []string{elsewhere}); !slices.Equal(found, []string{first, second, third}) {
		t.Fatalf("found %q", found)
	}
	login := t.TempDir()
	last := script(t, login, "tsynapse-test-login-tool", "exit 0")
	asking := newFinder(home, "linux", noVariable, func(context.Context) []string { return []string{login} })
	if found := asking.findAll(t.Context(), []string{"tsynapse-test-login-tool"}, nil); !slices.Equal(found, []string{last}) {
		t.Fatalf("the login shell found %q", found)
	}
}

func TestTheLogSaysOnceWhereAProgramWasLookedFor(t *testing.T) {
	home, onPath := t.TempDir(), t.TempDir()
	t.Setenv("PATH", strings.Join([]string{onPath, filepath.Join(home, "go/bin"), "relative", home + "-of-another"}, ":"))
	var log bytes.Buffer
	finder := newFinder(home, "darwin", noVariable, func(context.Context) []string { return []string{filepath.Join(home, ".nvm/bin"), onPath} })
	wantFound(t, finder, tool, "")
	finder.logger = slog.New(slog.NewTextHandler(&log, nil))
	for range 2 {
		wantFound(t, finder, tool, "")
	}
	want := "program=" + tool + ` folders="` + strings.Join([]string{
		onPath, "~/go/bin", home + "-of-another",
		"~/.local/bin", "~/bin", "~/.bun/bin", "~/.volta/bin", "~/.local/share/mise/shims", "~/.asdf/shims", "~/Library/Android/sdk/platform-tools",
		"/opt/homebrew/bin", "/usr/local/bin", "/usr/bin", "/bin", "/usr/sbin", "/sbin", "~/.nvm/bin",
	}, ", ")
	if said := log.String(); strings.Count(said, want+`"`) != 1 || strings.Count(said, "\n") != 1 {
		t.Fatalf("the log says %q, want once %q", said, want)
	}
	log.Reset()
	for range 2 {
		finder.findAll(t.Context(), []string{"tsynapse-no-such-tool"}, []string{filepath.Join(home, ".claude/local")})
	}
	if said := log.String(); !strings.Contains(said, ", ~/.claude/local\"") || strings.Count(said, "\n") != 1 {
		t.Fatalf("the log says %q, want the folders of the installer too, once", said)
	}
}

func TestTheLogNamesNoProgramThatSomebodyTyped(t *testing.T) {
	var log bytes.Buffer
	finder := newFinder(t.TempDir(), "linux", noVariable, func(context.Context) []string { return nil })
	finder.logger = slog.New(slog.NewTextHandler(&log, nil))
	if _, err := finder.locate(t.Context(), "tsynapse-no-such-tool"); err == nil || log.Len() != 0 {
		t.Fatalf("locate() = %v, the log says %q", err, log.String())
	}
	wantFound(t, finder, filepath.Join(t.TempDir(), tool), "")
	if log.Len() != 0 {
		t.Fatalf("the log says %q about a full path", log.String())
	}
}

func TestTheLogMissesWingetOnlyWhenItIsNowhere(t *testing.T) {
	data := t.TempDir()
	t.Setenv("PATH", t.TempDir())
	var log bytes.Buffer
	finder := newFinder(t.TempDir(), "windows", func(name string) string { return map[string]string{"LOCALAPPDATA": data}[name] }, func(context.Context) []string { return nil })
	finder.logger = slog.New(slog.NewTextHandler(&log, nil))
	alias := filepath.Join(data, "Microsoft", "WindowsApps", "winget.exe")
	if err := errors.Join(os.MkdirAll(filepath.Dir(alias), 0o700), executabletest.WriteFile(alias, []byte("#!/bin/sh\n"), 0o700)); err != nil {
		t.Fatal(err)
	}
	if path, err := finder.findWinget(t.Context()); path != alias || err != nil || log.Len() != 0 {
		t.Fatalf("findWinget() = %q, %v, the log says %q", path, err, log.String())
	}
	if err := os.Remove(alias); err != nil {
		t.Fatal(err)
	}
	if path, err := finder.findWinget(t.Context()); err == nil || strings.Count(log.String(), filepath.Dir(alias)) != 1 {
		t.Fatalf("findWinget() = %q, %v, the log says %q", path, err, log.String())
	}
}
