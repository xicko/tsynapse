package devices

import (
	"slices"
	"testing"

	"tailscale.com/ipn/ipnstate"

	"github.com/xicko/tsynapse/server/internal/core"
)

func (b *bench) wantUnusual(want ...core.SecurityEvent) {
	b.t.Helper()
	if got := b.Security.TakeNoted(); !slices.Equal(got, want) {
		b.t.Fatalf("noted %+v, want %+v", got, want)
	}
}

func TestANewDeviceIsNotedOnce(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	bench.wantUnusual()

	bench.sync(phone(), server())
	bench.sync(phone(), server())
	bench.wantUnusual(core.SecurityEvent{Kind: core.NewDevice, DeviceID: serverID, DeviceName: "server"})

	for range 3 {
		bench.sync(phone())
	}
	bench.sync(phone(), server())
	bench.wantUnusual()
}

func TestADeviceThatCameWhileTheHubWasOffIsNoted(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	bench.service = New(bench.Dependencies)
	bench.sync(phone(), server())
	bench.wantUnusual(core.SecurityEvent{Kind: core.NewDevice, DeviceID: serverID, DeviceName: "server"})
}

func TestANameThatMovesToAnotherDeviceIsNoted(t *testing.T) {
	t.Parallel()
	const impostorID = "n9"
	moved := core.SecurityEvent{Kind: core.MovedName, DeviceID: impostorID, DeviceName: "server", OtherDeviceID: serverID}
	tests := map[string]struct {
		formerName string
		want       core.SecurityEvent
	}{
		"the one before is gone": {want: moved},
		"the one before has another name": {formerName: "server-1", want: core.SecurityEvent{
			Kind: core.MovedName, DeviceID: impostorID, DeviceName: "server", OtherDeviceID: serverID, OtherName: "server-1",
		}},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			bench := newBench(t, phone(), server())
			bench.sync(phone())
			present := []*ipnstate.PeerStatus{phone(), peerOf(impostorID, "server", "linux", "100.64.0.9")}
			if test.formerName != "" {
				present = append(present, peerOf(serverID, test.formerName, "linux", "100.64.0.3"))
			}
			bench.sync(present...)
			bench.sync(present...)
			bench.wantUnusual(test.want)
		})
	}
}

func TestADeviceWithANewNameOfItsOwnIsNothingUnusual(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone(), server())
	bench.sync(phone(), peerOf(serverID, "cellar", "linux", "100.64.0.3"))
	bench.wantUnusual()
}

func TestANameWithoutADomainMayBelongToSeveralDevices(t *testing.T) {
	t.Parallel()
	first, second := phone(), peerOf("n9", "", "android", "100.64.0.9")
	first.DNSName, first.HostName = "", "localhost"
	second.DNSName, second.HostName = "", "localhost"
	bench := newBench(t, first)
	bench.sync(first, second)
	bench.wantUnusual(core.SecurityEvent{Kind: core.NewDevice, DeviceID: "n9", DeviceName: "localhost"})
}

func TestANewDeviceIsNotedLaterWhenItFailsAtFirst(t *testing.T) {
	t.Parallel()
	moved := core.SecurityEvent{Kind: core.MovedName, DeviceID: "n9", DeviceName: "server", OtherDeviceID: serverID}
	tests := map[string]struct {
		later []*ipnstate.PeerStatus
	}{
		"it is still there":    {later: []*ipnstate.PeerStatus{phone(), peerOf("n9", "server", "linux", "100.64.0.9")}},
		"it is gone meanwhile": {later: []*ipnstate.PeerStatus{phone()}},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			bench := newBench(t, phone(), server())
			bench.Security.IsBroken = true
			bench.sync(phone(), peerOf("n9", "server", "linux", "100.64.0.9"))
			bench.sync(test.later...)
			bench.sync(test.later...)
			bench.wantUnusual()

			bench.start()
			bench.Security.IsBroken = false
			bench.sync(test.later...)
			bench.sync(test.later...)
			bench.wantUnusual(moved)
		})
	}
}
