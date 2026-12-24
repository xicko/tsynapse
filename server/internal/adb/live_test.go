package adb

import (
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
)

func TestAPhoneIsMadeReadyForALiveView(t *testing.T) {
	t.Parallel()
	service, fixture, nodes := newService(map[string]*fakeNode{"a": listing().connectsAs(stateReady)}, phone)
	got, err := service.ReadyForLive(t.Context(), phone.ID, []string{"logcat", "private-name"})
	if want := (core.LivePhone{NodeID: "a", Serial: phoneSerial, Command: "logcat"}); err != nil || got != want {
		t.Fatalf("ready = %+v, %v, want %+v", got, err, want)
	}
	if got, err := service.ReadyForLive(t.Context(), phone.ID, nil); err != nil || got.Command != "shell" {
		t.Fatalf("without arguments = %+v, %v, want the shell", got, err)
	}
	if calls := nodes.calls(); len(calls) == 0 || len(fixture.Audit.Entries()) != 0 {
		t.Fatalf("calls = %q, audit = %+v", calls, fixture.Audit.Entries())
	}
}

func TestALiveViewIsRefused(t *testing.T) {
	t.Parallel()
	guessed := phone
	guessed.ADBGuessed = true
	closed := map[string]*fakeNode{"a": failingToConnect("adb could not connect: Connection refused")}
	for name, test := range map[string]struct {
		device    core.Device
		nodes     map[string]*fakeNode
		arguments []string
		kind      string
		action    string
		outcome   core.Outcome
	}{
		"a command for the computer": {phone, nil, []string{"kill-server"}, "", "adb.live.kill-server", core.Refused},
		"an unknown command":         {phone, nil, []string{"private-name"}, "", "adb.live", core.Refused},
		"a port that was only tried": {guessed, map[string]*fakeNode{"a": listing(inState(stateReady))}, nil, unconfirmed, "adb.live.shell", core.Refused},
		"a closed port":              {phone, closed, []string{"logcat"}, refused, "adb.live.logcat", core.Failed},
		"no computer":                {phone, nil, []string{"logcat"}, noComputer, "adb.live.logcat", core.Failed},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			service, fixture, _ := newService(test.nodes, test.device)
			_, err := service.ReadyForLive(t.Context(), phone.ID, test.arguments)
			if err == nil || test.kind != "" && !core.HasProblem(err, test.kind) {
				t.Fatalf("error = %v, want %s", err, test.kind)
			}
			wantAudit(t, fixture, test.action, test.outcome)
		})
	}
}

func TestAScreenIsNotShownOverAPortThatWasOnlyTried(t *testing.T) {
	t.Parallel()
	guessed := phone
	guessed.ADBGuessed = true
	service, fixture, _ := newService(map[string]*fakeNode{"a": listing(inState(stateReady))}, guessed)
	if _, err := service.ReadyForScreen(t.Context(), phone.ID); !core.HasProblem(err, unconfirmed) {
		t.Fatalf("error = %v, want %s", err, unconfirmed)
	}
	wantAudit(t, fixture, core.ScreenAction, core.Refused)
}
