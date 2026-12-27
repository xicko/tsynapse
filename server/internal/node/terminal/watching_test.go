//go:build darwin || linux

package terminal

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node/agenthooks"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestTheAppTurnsTheWatchOnAndOff(t *testing.T) {
	folder := t.TempDir()
	program, settings := filepath.Join(folder, "tsyn"), agenthooks.Settings{Path: filepath.Join(folder, "settings.json")}
	for _, name := range []string{program, filepath.Join(folder, "claude")} {
		if err := os.WriteFile(name, []byte("#!/bin/sh\n"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	executor := New(config.Node{}, slog.New(slog.DiscardHandler))
	executor.agents = func() (agentSettings, error) { return agentSettings{settings: settings, program: program}, nil }
	linked := linkTo(t, executor.Handlers(nil))
	ask := func(on *bool) (told nodelink.TerminalWatched, err error) {
		err = linked.hub.Call(t.Context(), nodelink.MethodTerminalWatch, nodelink.TerminalWatch{On: on}, &told)
		return told, err
	}
	t.Setenv("PATH", folder+string(filepath.ListSeparator)+os.Getenv("PATH"))
	for _, step := range []struct {
		on   *bool
		want bool
	}{{nil, false}, {new(true), true}, {nil, true}, {new(false), false}} {
		if told, err := ask(step.on); err != nil || told != (nodelink.TerminalWatched{Available: true, On: step.want}) {
			t.Fatalf("it says %+v, %v, want on: %t", told, err, step.want)
		}
	}
	if err := os.WriteFile(settings.Path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if told, err := ask(nil); err != nil || !told.Unreadable {
		t.Fatalf("broken settings give %+v, %v", told, err)
	}
	if _, err := ask(new(true)); !nodelink.HasCode(err, nodelink.CodeUnavailable) || !strings.Contains(err.Error(), "mistake") {
		t.Fatalf("broken settings are changed: %v", err)
	}
}
