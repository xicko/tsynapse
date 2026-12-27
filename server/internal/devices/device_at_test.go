package devices

import (
	"context"
	"errors"
	"net/netip"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
)

func (t *town) wantAt(address, seenBy, want string) {
	t.t.Helper()
	t.wantAtTime(t.clock.read(), address, seenBy, want)
}

func (t *town) wantAtTime(at time.Time, address, seenBy, want string) {
	t.t.Helper()
	got, err := t.service.DeviceAt(t.t.Context(), netip.MustParseAddr(address), seenBy, at)
	if errors.Is(err, core.ErrNotFound) {
		err = nil
	}
	if err != nil || got != want {
		t.t.Fatalf("%s seen by %s is %q, %v, want %q", address, seenBy, got, err, want)
	}
}

func (t *town) wantOut(address, deviceID string, want bool) {
	t.t.Helper()
	if got, err := t.service.ReachesFrom(t.t.Context(), deviceID, netip.MustParseAddr(address), t.clock.read()); err != nil || got != want {
		t.t.Fatalf("whether %s is out there at %s is %v, %v, want %v", deviceID, address, got, err, want)
	}
}

func TestAnAddressBelongsToADevice(t *testing.T) {
	t.Parallel()
	town := newTown(t, phone(), server(), tv())
	town.put(laptopAddress, firstPublic, "192.168.7.20")
	town.put(phoneAddress, firstPublic, "192.168.7.23")
	town.put(serverAddress, secondPublic, "192.168.7.40")
	town.put(tvAddress, firstPublic, "192.168.7.50")
	town.look()
	town.wantTogether(laptopID, phoneID, tvID)

	town.wantAt(phoneAddress, serverID, phoneID)
	town.wantAt("192.168.7.23", laptopID, phoneID)
	town.wantAt("192.168.7.23", serverID, "")
	town.wantAt("192.168.7.99", laptopID, "")
	town.wantAt(firstPublic, laptopID, "")
	town.wantAt("::1", laptopID, laptopID)

	town.wantOut(firstPublic, laptopID, true)
	town.wantOut(firstPublic, phoneID, true)
	town.wantOut(firstPublic, serverID, false)
	town.wantOut("192.168.7.20", laptopID, false)

	before := town.clock.read()
	town.look()
	town.turnOff(tvID)
	town.look()
	town.look()
	town.wantAt("192.168.7.50", laptopID, "")
	town.wantAtTime(before, "192.168.7.50", laptopID, tvID)
	town.wantAt(tvAddress, laptopID, tvID)
	town.wantOut(firstPublic, tvID, false)
}

func TestAnAddressOnTheInternetBelongsToTheDeviceThatHasIt(t *testing.T) {
	t.Parallel()
	const own, neighbour = "2001:db8:7::23", "2001:db8:7::99"
	town := newTown(t, phone(), server())
	town.put(laptopAddress, firstPublic, "192.168.7.20", "2001:db8:7::20")
	town.put(phoneAddress, firstPublic, "192.168.7.23", own, "fd00::23")
	town.put(serverAddress, secondPublic)

	unlooked, end := context.WithTimeout(t.Context(), time.Millisecond)
	defer end()
	if _, err := town.service.DeviceAt(unlooked, netip.MustParseAddr(own), serverID, town.clock.read()); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("before the hub knows where the devices are the answer is %v", err)
	}

	town.look()
	town.wantAt(own, serverID, phoneID)
	town.wantAt(neighbour, laptopID, "")
	town.wantAt("fd00::23", laptopID, "")

	before := town.clock.read()
	town.look()
	town.turnOff(phoneID)
	town.look()
	town.look()
	town.wantAt(own, serverID, "")
	town.wantAtTime(before, own, serverID, phoneID)
}
