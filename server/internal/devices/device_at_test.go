package devices

import (
	"errors"
	"net/netip"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
)

func (t *town) wantAt(address, seenBy, want string) {
	t.t.Helper()
	got, err := t.service.DeviceAt(t.t.Context(), netip.MustParseAddr(address), seenBy)
	if errors.Is(err, core.ErrNotFound) {
		err = nil
	}
	if err != nil || got != want {
		t.t.Fatalf("%s seen by %s is %q, %v, want %q", address, seenBy, got, err, want)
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

	town.turnOff(tvID)
	town.look()
	town.look()
	town.wantAt("192.168.7.50", laptopID, "")
	town.wantAt(tvAddress, laptopID, tvID)
}
