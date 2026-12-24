package node

import (
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
)

func parsed(addresses ...string) []netip.Addr {
	found := make([]netip.Addr, len(addresses))
	for index, address := range addresses {
		found[index] = netip.MustParseAddr(address)
	}
	return found
}

func TestTheNodeCallsFromItsTailnetAddress(t *testing.T) {
	t.Parallel()
	both := parsed("100.64.0.5", "fd7a:115c:a1e0::5")
	for name, test := range map[string]struct {
		own, hub []netip.Addr
		from, to string
	}{
		"to an address":                    {both, parsed("100.64.0.9"), "100.64.0.5", "100.64.0.9"},
		"to an IPv6 address":               {both, parsed("fd7a:115c:a1e0::9"), "fd7a:115c:a1e0::5", "fd7a:115c:a1e0::9"},
		"to a name with both":              {both, parsed("fd7a:115c:a1e0::9", "100.64.0.9"), "100.64.0.5", "100.64.0.9"},
		"to a name with another address":   {both, parsed("192.0.2.9", "100.64.0.9"), "100.64.0.5", "100.64.0.9"},
		"with IPv6 only":                   {parsed("fd7a:115c:a1e0::5"), parsed("100.64.0.9", "fd7a:115c:a1e0::9"), "fd7a:115c:a1e0::5", "fd7a:115c:a1e0::9"},
		"to an address inside IPv6":        {both, parsed("::ffff:100.64.0.9"), "100.64.0.5", "100.64.0.9"},
		"to a place outside the tailnet":   {both, parsed("192.0.2.9", "2001:db8::9"), "", ""},
		"to a hub that has only the other": {parsed("100.64.0.5"), parsed("fd7a:115c:a1e0::9"), "", ""},
		"without an address of its own":    {nil, parsed("100.64.0.9"), "", ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			from, to, found := matching(test.own, onTailnet(test.hub))
			if found != (test.from != "") || (found && (from.String() != test.from || to.String() != test.to)) {
				t.Fatalf("calls %s from %s, %v, want %s from %s", to, from, found, test.to, test.from)
			}
		})
	}
}

func TestAHubOutsideTheTailnetNeedsNoTailscale(t *testing.T) {
	t.Parallel()
	hub := httptest.NewServer(http.NotFoundHandler())
	defer hub.Close()
	_, port, err := net.SplitHostPort(hub.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	open := besideOtherVPNs(fakeTailnet{err: errors.New("tailscale is not running")})
	for _, host := range []string{"127.0.0.1", "localhost"} {
		connection, err := open(t.Context(), "tcp", net.JoinHostPort(host, port))
		if err != nil {
			t.Fatalf("open %s: %v", host, err)
		}
		_ = connection.Close()
	}
}

func TestWithoutTailscaleNoNetworkIsAskedForTheHub(t *testing.T) {
	t.Parallel()
	away := errors.New("tailscale is not running")
	began := time.Now()
	_, err := besideOtherVPNs(fakeTailnet{err: away})(t.Context(), "tcp", "100.64.0.9:7420")
	if !errors.Is(err, away) || time.Since(began) > dialTimeout/2 {
		t.Fatalf("open() = %v after %s, want %v at once", err, time.Since(began), away)
	}
}

func TestEveryCallOfTheNodeTakesThisWay(t *testing.T) {
	t.Parallel()
	hub := newDialer(config.Node{}, "", fakeTailnet{own: "100.64.0.5"})
	if _, err := hub.open(t.Context(), "tcp", "100.64.0.9:7420"); err == nil || !strings.Contains(err.Error(), "100.64.0.5:0->") {
		t.Fatalf("open() = %v, want the tailnet address of this computer as the start", err)
	}
}
