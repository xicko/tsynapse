package comeback

import (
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

func TestASessionOfTmuxIsKeptWithTheFoldersOfItsWindows(t *testing.T) {
	t.Parallel()
	computer := tmuxtest.New(t)
	computer.Run("new-session", "-d", "-s", "work", "-n", "edit", "-c", computer.Folder)
	computer.Run("new-window", "-d", "-t", "work", "-n", "logs", "-c", "/")
	found, err := sessionsOf(t.Context(), tmux.Named(computer.Name))
	if err != nil || len(found) != 1 || found[0].Name != "work" {
		t.Fatalf("found %+v, %v", found, err)
	}
	if want := []Window{{Name: "edit", Folder: computer.Folder}, {Name: "logs", Folder: "/"}}; !slices.Equal(found[0].Windows, want) {
		t.Errorf("the windows are %+v, want %+v", found[0].Windows, want)
	}
}
