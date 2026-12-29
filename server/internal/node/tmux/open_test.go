//go:build darwin || linux

package tmux_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/tmux"
	"github.com/xicko/tsynapse/server/internal/node/tmux/tmuxtest"
	"github.com/xicko/tsynapse/server/internal/until"
)

func TestANameIsNeverACommand(t *testing.T) {
	t.Parallel()
	computer := tmuxtest.New(t)
	server := tmux.Named(computer.Name)
	marks := t.TempDir()
	order := func(name string) string { return "a #(touch " + filepath.Join(marks, name) + ") #{host} b" }
	odd := filepath.Join(computer.Folder, "a #{host} #(id) ##x; 'y'")
	if err := os.Mkdir(odd, 0o700); err != nil {
		t.Fatal(err)
	}
	places := []tmux.Place{{Window: order("first"), Folder: odd}, {Window: order("second"), Folder: odd}}
	if err := server.Open(t.Context(), order("session"), places); err != nil {
		t.Fatal(err)
	}
	computer.WaitForFolders()
	listed, err := server.List(t.Context())
	if err != nil || len(listed) != 1 || listed[0].Name != order("session") {
		t.Fatalf("the sessions are %+v, %v", listed, err)
	}
	for number, window := range listed[0].Windows {
		if window.Name != places[number].Window || window.Panes[0].Directory != odd {
			t.Errorf("window %d is %q in %q", number, window.Name, window.Panes[0].Directory)
		}
	}
	computer.Run("run-shell", "touch "+filepath.Join(marks, "last"))
	until.True(t, "tmux has worked through its commands", func() bool {
		_, err := os.Stat(filepath.Join(marks, "last"))
		return err == nil
	})
	ran, err := os.ReadDir(marks)
	if err != nil || slices.ContainsFunc(ran, func(one os.DirEntry) bool { return one.Name() != "last" }) {
		t.Errorf("a name ran as a command: %v, %v", ran, err)
	}
}
