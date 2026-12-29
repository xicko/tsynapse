package comeback

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/tmux"
	"github.com/xicko/tsynapse/server/internal/node/tmux/tmuxtest"
)

func TestOnlyAServiceThatSomebodyWantsMatters(t *testing.T) {
	t.Parallel()
	for _, one := range []struct {
		what, unit, state, kind string
		triggers                []string
		want                    bool
	}{
		{"one that starts by itself", "cron.service", "enabled", "simple", nil, true},
		{"one that also a socket starts", "docker.service", "enabled", "notify", []string{"docker.socket"}, true},
		{"one that a person started", "web.service", "disabled", "simple", nil, true},
		{"one that a socket starts", "print.service", "disabled", "simple", []string{"print.socket"}, false},
		{"one that others need", "hostname.service", "static", "simple", nil, false},
		{"one that the bus starts", "polkit.service", "enabled", "dbus", nil, false},
		{"one without a file", "run-1.service", "transient", "simple", nil, false},
		{"tsynapse itself", ownService, "enabled", "simple", nil, false},
	} {
		if got := matters(one.unit, one.state, one.kind, one.triggers); got != one.want {
			t.Errorf("%s matters: %v", one.what, got)
		}
	}
}

func TestTheRealSystemNamesItsServices(t *testing.T) {
	t.Parallel()
	found, err := (&services{counts: map[string]bool{}}).list(t.Context())
	if err != nil {
		t.Skipf("no systemd answers here: %v", err)
	}
	if !slices.ContainsFunc(found, func(one Thing) bool { return one.OfSystem && one.Name != "" }) {
		t.Errorf("found %+v", found)
	}
	if start, err := startOfComputer(); err != nil || start == "" {
		t.Errorf("the start is %q, %v", start, err)
	}
}

func TestASessionOfTmuxIsOpenedAgainInItsFolders(t *testing.T) {
	t.Parallel()
	computer := tmuxtest.New(t)
	server := tmux.Named(computer.Name)
	folder := computer.Folder + "/it's a; folder"
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	computer.Run("new-session", "-d", "-s", "work", "-n", "edit", "-c", folder)
	computer.Run("new-window", "-d", "-t", "work", "-n", "logs", "-c", "/")
	computer.WaitForFolders()
	start := "monday"
	node := func() *Keeper {
		keeper := New(computer.Folder, slog.New(slog.DiscardHandler))
		keeper.start = func() (string, error) { return start, nil }
		keeper.listers = map[Kind]Lister{Tmux: func(ctx context.Context) ([]Thing, error) { return sessionsOf(ctx, server) }}
		keeper.starters = map[Kind]starter{Tmux: func(ctx context.Context, one Thing) error { return openSession(ctx, server, one) }}
		if err := keeper.begin(); err != nil {
			t.Fatal(err)
		}
		return keeper
	}
	before := node()
	look(t, before, 2)
	computer.Run("kill-server")

	start = "tuesday"
	after := node()
	look(t, after, 1)
	wantMissing(t, after, "tmux:work")
	if err := after.StartAgain(t.Context(), "tmux:other"); !errors.Is(err, ErrNotMissing) {
		t.Errorf("something else gives %v", err)
	}
	if err := after.StartAgain(t.Context(), "tmux:work"); err != nil {
		t.Fatal(err)
	}
	wantMissing(t, after)
	computer.WaitForFolders()
	found, err := sessionsOf(t.Context(), server)
	if err != nil || len(found) != 1 || !slices.Equal(found[0].Windows, []Window{{Name: "edit", Folder: folder}, {Name: "logs", Folder: "/"}}) {
		t.Errorf("opened again is %+v, %v", found, err)
	}
}

func TestASessionOfTmuxIsKeptWithTheFoldersOfItsWindows(t *testing.T) {
	t.Parallel()
	computer := tmuxtest.New(t)
	computer.Run("new-session", "-d", "-s", "work", "-n", "edit", "-c", computer.Folder)
	computer.Run("new-window", "-d", "-t", "work", "-n", "logs", "-c", "/")
	computer.WaitForFolders()
	found, err := sessionsOf(t.Context(), tmux.Named(computer.Name))
	if err != nil || len(found) != 1 || found[0].Name != "work" {
		t.Fatalf("found %+v, %v", found, err)
	}
	if want := []Window{{Name: "edit", Folder: computer.Folder}, {Name: "logs", Folder: "/"}}; !slices.Equal(found[0].Windows, want) {
		t.Errorf("the windows are %+v, want %+v", found[0].Windows, want)
	}
}
