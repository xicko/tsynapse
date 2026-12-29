package devices

import (
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) tellReadiness(nodeID string, checks ...nodelink.WakeCheck) error {
	b.t.Helper()
	body, err := json.Marshal(nodelink.WakeReadiness{Checks: checks})
	if err != nil {
		b.t.Fatal(err)
	}
	_, err = b.service.LinkHandlers(nodeID)[nodelink.MethodWakeReadiness](b.t.Context(), body, nil)
	return err
}

func TestAMacThatMayNotUseTheLocalNetworkSaysSo(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	tell := func(isRefused bool) {
		t.Helper()
		body, err := json.Marshal(nodelink.WakeReadiness{CannotWakeOthers: isRefused, Checks: []nodelink.WakeCheck{checkOf(nodelink.WakeCheckCable, nodelink.WakeCheckOK)}})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := bench.service.LinkHandlers(laptopID)[nodelink.MethodWakeReadiness](t.Context(), body, nil); err != nil {
			t.Fatal(err)
		}
		if got := bench.device(laptopID).CannotWakeOthers; got != isRefused {
			t.Errorf("the page says %v, not %v", got, isRefused)
		}
	}
	tell(false)
	bench.events.take()
	tell(true)
	bench.wantEvents(updated(laptopID))
	tell(true)
	bench.wantEvents()
	tell(false)
	bench.wantEvents(updated(laptopID))
	if bench.device(phoneID).CannotWakeOthers {
		t.Error("another device says it too")
	}
}

func (b *bench) wantReadiness(deviceID, state string, checks ...WakeCheck) {
	b.t.Helper()
	found := b.device(deviceID).WakeReadiness
	if found == nil || found.State != state || !slices.Equal(found.Checks, checks) {
		b.t.Fatalf("readiness = %+v, want %s with %+v", found, state, checks)
	}
}

func checkOf(name nodelink.WakeCheckName, state nodelink.WakeCheckState) nodelink.WakeCheck {
	return nodelink.WakeCheck{Name: name, State: state}
}

func TestReadinessIsKeptWhileTheComputerIsOff(t *testing.T) {
	t.Parallel()
	bench := newBench(t, server())
	if readiness := bench.device(serverID).WakeReadiness; readiness != nil {
		t.Fatalf("nothing was read, but there is %+v", *readiness)
	}
	cable := nodelink.WakeCheck{Name: nodelink.WakeCheckCable, State: nodelink.WakeCheckOK, Card: "eth\x000"}
	packet := checkOf(nodelink.WakeCheckMagicPacket, nodelink.WakeCheckOK)
	if err := bench.tellReadiness(serverID, cable, packet); err != nil {
		t.Fatal(err)
	}
	bench.wantEvents(updated(serverID))
	want := []WakeCheck{{Name: "cable", State: "ok", Card: "eth0"}, {Name: "magic-packet", State: "ok"}}
	bench.wantReadiness(serverID, wakeReady, want...)

	bench.clock.advance(15 * time.Minute)
	readAt := bench.clock.read()
	if err := bench.tellReadiness(serverID, cable, packet); err != nil {
		t.Fatal(err)
	}
	bench.wantEvents()
	bench.sync(offline(server()))
	bench.start()
	bench.wantReadiness(serverID, wakeReady, want...)
	if got := bench.device(serverID).WakeReadiness.ReadAt; !got.Equal(readAt) {
		t.Fatalf("read at %s, want %s", got, readAt)
	}
	bench.events.take()
	packet.State = nodelink.WakeCheckMissing
	if err := bench.tellReadiness(serverID, cable, packet); err != nil {
		t.Fatal(err)
	}
	bench.wantEvents(updated(serverID))
}

func TestWhatIsNotReadIsNeverReady(t *testing.T) {
	t.Parallel()
	bench := newBench(t, server())
	for name, test := range map[string]struct {
		states []nodelink.WakeCheckState
		want   string
	}{
		"all right":              {[]nodelink.WakeCheckState{"ok", "ok"}, wakeReady},
		"with a limit":           {[]nodelink.WakeCheckState{"ok", "limited"}, wakeReady},
		"one is missing":         {[]nodelink.WakeCheckState{"unknown", "missing", "ok"}, wakeNotReady},
		"one was not read":       {[]nodelink.WakeCheckState{"ok", "unknown"}, wakeReadyUnknown},
		"a state from the later": {[]nodelink.WakeCheckState{"ok", "splendid"}, wakeReadyUnknown},
		"nothing":                {nil, wakeReadyUnknown},
	} {
		var checks []nodelink.WakeCheck
		for index, state := range test.states {
			checks = append(checks, checkOf([]nodelink.WakeCheckName{"cable", "magic-packet", "something-new"}[index], state))
		}
		if err := bench.tellReadiness(serverID, checks...); err != nil {
			t.Fatal(err)
		}
		if found := bench.device(serverID).WakeReadiness; found == nil || found.State != test.want || len(found.Checks) != len(checks) {
			t.Fatalf("%s: %+v, want %s", name, found, test.want)
		}
	}
}

func TestAnOddReportOfReadiness(t *testing.T) {
	t.Parallel()
	bench := newBench(t, server())
	if err := bench.tellReadiness(serverID, make([]nodelink.WakeCheck, mostWakeChecks+1)...); !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Fatalf("too many checks: %v", err)
	}
	if err := bench.tellReadiness("n9", checkOf("cable", "ok")); !nodelink.HasCode(err, nodelink.CodeNotFound) {
		t.Fatalf("an unknown device: %v", err)
	}
	if err := bench.tellReadiness(serverID, checkOf("cable", "ok"), checkOf("cable", "missing"), checkOf("<b>", "missing"), checkOf("", "ok")); err != nil {
		t.Fatal(err)
	}
	bench.wantReadiness(serverID, wakeReady, WakeCheck{Name: "cable", State: "ok"})
}

func TestNothingAboutWakingTheComputerOfTheHubOrAPhone(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	for _, deviceID := range []string{laptopID, phoneID} {
		if err := bench.tellReadiness(deviceID, checkOf("cable", "ok")); err != nil {
			t.Fatal(err)
		}
	}
	bench.service.hubDevice.Store(new(laptopID))
	if device := bench.device(laptopID); device.WakeReadiness != nil || device.WakeHelp != nil || !device.HostsHub {
		t.Fatalf("the computer of the hub says %+v and %+v", device.WakeReadiness, device.WakeHelp)
	}
	if readiness := bench.device(phoneID).WakeReadiness; readiness != nil {
		t.Fatalf("a phone says %+v", *readiness)
	}
}
