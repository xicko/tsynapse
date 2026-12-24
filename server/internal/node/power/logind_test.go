package power

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type begun struct {
	action nodelink.PowerAction
	force  bool
}

type fakeDesktop struct {
	locked bool
	deaf   bool
}

func (d *fakeDesktop) Lock(context.Context) error {
	d.locked = !d.deaf
	return nil
}

func (d *fakeDesktop) IsLocked(context.Context) (bool, error) { return d.locked, nil }

type fakeLogin struct {
	answers    map[nodelink.PowerAction]string
	gone       error
	inhibitors []inhibitor
	desktops   []desktopSession
	unsaved    bool
	begun      []begun
}

func (l *fakeLogin) Can(_ context.Context, action nodelink.PowerAction) (string, error) {
	return l.answers[action], l.gone
}

func (l *fakeLogin) Inhibitors(context.Context) ([]inhibitor, error) { return l.inhibitors, l.gone }

func (l *fakeLogin) Begin(_ context.Context, action nodelink.PowerAction, force bool) error {
	l.begun = append(l.begun, begun{action, force})
	return nil
}

func (l *fakeLogin) Desktops(context.Context) ([]desktopSession, error) { return l.desktops, l.gone }

func (l *fakeLogin) DesktopRefuses(context.Context) bool { return l.unsaved }

func TestLinuxOffersWhatPolkitAllows(t *testing.T) {
	t.Parallel()
	login := &fakeLogin{
		answers: map[nodelink.PowerAction]string{
			nodelink.PowerSleep:    "na",
			nodelink.PowerShutDown: "challenge",
			nodelink.PowerRestart:  "inhibitor-blocked",
		},
		desktops: []desktopSession{&fakeDesktop{}},
	}
	offer := linux{manager: login}.Look(t.Context())
	if !slices.Equal(offer.Actions, []nodelink.PowerAction{nodelink.PowerRestart, nodelink.PowerLock}) {
		t.Fatalf("offer = %+v", offer)
	}
	if reasonFor(offer, nodelink.PowerSleep) != errNotHere.Error() || reasonFor(offer, nodelink.PowerShutDown) != errNeedsPassword.Error() {
		t.Fatalf("missing = %+v", offer.Missing)
	}
	login.gone = errors.New("no such socket")
	if offer := (linux{manager: login}).Look(t.Context()); len(offer.Actions) != 0 || reasonFor(offer, nodelink.PowerSleep) != errNoLogind.Error() {
		t.Fatalf("without logind = %+v", offer)
	}
}

func TestAProgramMayStopLinux(t *testing.T) {
	t.Parallel()
	login := &fakeLogin{inhibitors: []inhibitor{
		{What: "sleep", Who: "a player", Mode: "block"},
		{What: "shutdown:sleep", Who: "an editor", Mode: "delay"},
	}}
	computer := linux{manager: login}
	shutDown := nodelink.PowerChange{Action: nodelink.PowerShutDown}
	if err := computer.Start(t.Context(), shutDown); err != nil {
		t.Fatalf("nothing stops a shutdown, and it failed: %v", err)
	}
	if err := computer.Start(t.Context(), nodelink.PowerChange{Action: nodelink.PowerSleep}); !errors.As(err, &blockedError{}) || err.Error() != "stopped by a player" {
		t.Fatalf("sleep = %v", err)
	}
	login.inhibitors = append(login.inhibitors, inhibitor{What: "idle:shutdown", Who: "an updater", Mode: "block"})
	if err := computer.Start(t.Context(), shutDown); !errors.As(err, &blockedError{}) || err.Error() != "stopped by an updater" {
		t.Fatalf("shut down = %v", err)
	}
	login.inhibitors, login.unsaved = nil, true
	if err := computer.Start(t.Context(), shutDown); !errors.As(err, &blockedError{}) || !errors.Is(err, errUnsaved) {
		t.Fatalf("shut down with unsaved work = %v", err)
	}
	if err := computer.Start(t.Context(), nodelink.PowerChange{Action: nodelink.PowerSleep}); err != nil {
		t.Fatalf("sleep keeps unsaved work, and it failed: %v", err)
	}
	shutDown.Force = true
	if err := computer.Start(t.Context(), shutDown); err != nil {
		t.Fatal(err)
	}
	if want := []begun{{nodelink.PowerShutDown, false}, {nodelink.PowerSleep, false}, {nodelink.PowerShutDown, true}}; !slices.Equal(login.begun, want) {
		t.Fatalf("began %+v, want %+v", login.begun, want)
	}
}

func TestALinuxDesktopConfirmsItsLock(t *testing.T) {
	t.Parallel()
	lock := nodelink.PowerChange{Action: nodelink.PowerLock}
	for name, test := range map[string]struct {
		desktops []desktopSession
		want     error
	}{
		"it locks":         {[]desktopSession{&fakeDesktop{}, &fakeDesktop{locked: true}}, nil},
		"it does not hear": {[]desktopSession{&fakeDesktop{deaf: true}}, errNotConfirmed},
		"nobody is there":  {nil, errNoDesktop},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if err := (linux{manager: &fakeLogin{desktops: test.desktops}}).Start(t.Context(), lock); !errors.Is(err, test.want) {
				t.Fatalf("Start() = %v, want %v", err, test.want)
			}
		})
	}
}
