//go:build darwin || linux

package terminal

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node/agenthooks"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestTheAppTurnsTheWatchOnAndOff(t *testing.T) {
	folder := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", folder)
	executor := New(config.Node{}, slog.New(slog.DiscardHandler))
	executor.agents = func(context.Context) (agenthooks.Agents, error) { return agenthooks.In(folder, agenthooks.Claude), nil }
	linked := linkTo(t, executor.Handlers(nil))
	ask := func(on *bool) (told nodelink.TerminalWatched, err error) {
		err = linked.hub.Call(t.Context(), nodelink.MethodTerminalWatch, nodelink.TerminalWatch{On: on}, &told)
		return told, err
	}
	for _, step := range []struct {
		on   *bool
		want bool
	}{{nil, false}, {new(true), true}, {nil, true}, {new(false), false}} {
		if told, err := ask(step.on); err != nil || !told.Available || told.On != step.want || slices.Contains(told.Silent, agenthooks.Claude) == step.want {
			t.Fatalf("it says %+v, %v, want on: %t", told, err, step.want)
		}
	}
	if err := os.WriteFile(filepath.Join(folder, "settings.json"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if told, err := ask(nil); err != nil || !told.Unreadable {
		t.Fatalf("broken settings give %+v, %v", told, err)
	}
	if _, err := ask(new(true)); !nodelink.HasCode(err, nodelink.CodeUnavailable) || !strings.Contains(err.Error(), "mistake") {
		t.Fatalf("broken settings are changed: %v", err)
	}
}
