package wts

import (
	"net/netip"
	"testing"
)

func TestTheAddressOfAGuestLiesBehindTwoBytes(t *testing.T) {
	t.Parallel()
	guest := clientAddress{Family: familyIPv4, Bytes: [20]byte{0, 0, 100, 64, 0, 9}}
	if got := guest.address(); got != netip.MustParseAddr("100.64.0.9") {
		t.Errorf("read %s", got)
	}
	guest.Family = 23
	if got := guest.address(); got.IsValid() {
		t.Errorf("read %s of a kind that has no known form", got)
	}
}
