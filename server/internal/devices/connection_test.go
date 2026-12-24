package devices

import (
	"testing"

	"tailscale.com/ipn/ipnstate"
)

func TestADeviceSaysHowTheHubReachesIt(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	tests := map[string]struct {
		change func(peer *ipnstate.PeerStatus)
		want   Connection
	}{
		"idle":       {func(peer *ipnstate.PeerStatus) { peer.CurAddr = "198.51.100.7:41641" }, Connection{Way: wayIdle, Relay: "nyc"}},
		"direct":     {func(peer *ipnstate.PeerStatus) { peer.Active, peer.CurAddr = true, "198.51.100.7:41641" }, Connection{Way: wayDirect, Relay: "nyc"}},
		"relay":      {func(peer *ipnstate.PeerStatus) { peer.Active = true }, Connection{Way: wayRelay, Relay: "nyc"}},
		"peer relay": {func(peer *ipnstate.PeerStatus) { peer.Active, peer.PeerRelay = true, "198.51.100.9:7:vni:1" }, Connection{Way: wayPeerRelay, Relay: "nyc"}},
	}
	for name, test := range tests {
		peer := phone()
		peer.Relay = "nyc"
		test.change(peer)
		bench.sync(peer)
		if got := bench.device(phoneID).Connection; got == nil || *got != test.want {
			t.Errorf("%s: connection = %+v, want %+v", name, got, test.want)
		}
	}
	bench.sync(offline(phone()))
	if got := bench.device(phoneID).Connection; got != nil {
		t.Errorf("a device that is off has the connection %+v", *got)
	}
	if got := bench.device(laptopID).Connection; got != nil {
		t.Errorf("the hub has the connection %+v to itself", *got)
	}
}
