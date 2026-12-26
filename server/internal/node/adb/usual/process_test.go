package usual

import (
	"net"
	"net/netip"
	"slices"
	"strings"
	"testing"

	connections "github.com/shirou/gopsutil/v4/net"
)

func TestOnlyTheProgramAtTheAddressIsFound(t *testing.T) {
	t.Parallel()
	_, server := startServer(t, "")
	if _, _, isFound, err := server.ownProgram(t.Context()); err != nil || !isFound {
		t.Fatalf("found %v, %v", isFound, err)
	}
	elsewhere := Server{network: "tcp", address: strings.Replace(server.address, "127.0.0.1", "127.0.0.2", 1)}
	if found, _, isFound, err := elsewhere.ownProgram(t.Context()); err != nil || isFound {
		t.Fatalf("at another address with the same port: %+v, %v", found, err)
	}

	at := netip.MustParseAddrPort("127.0.0.1:5037")
	for name, test := range map[string]struct {
		listens []string
		want    int32
	}{
		"at every address":              {[]string{"192.0.2.1", "0.0.0.0"}, 2},
		"at every address, as lsof":     {[]string{"*"}, 1},
		"at this address and at every":  {[]string{"::", "127.0.0.1", "0.0.0.0"}, 2},
		"only at the one of the second": {[]string{"127.0.0.2", "::1"}, 0},
	} {
		var open []connections.ConnectionStat
		for index, host := range test.listens {
			open = append(open, connections.ConnectionStat{Status: listens, Laddr: connections.Addr{IP: host, Port: 5037}, Pid: int32(index + 1)})
		}
		if found := listenerAt(at, open); found != test.want {
			t.Errorf("%s: %d, want %d", name, found, test.want)
		}
	}
}

func TestAProgramCountsBeforeTheServerHasAcceptedIt(t *testing.T) {
	t.Parallel()
	busy, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = busy.Close() }()
	server := At(busy.Addr().String())
	client, err := server.Dial(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Close() }()
	if _, clients, isFound, err := server.ownProgram(t.Context()); err != nil || !isFound || !slices.Contains(clients, PortOf(client)) {
		t.Fatalf("found %v with %v, want the client at %d, %v", isFound, clients, PortOf(client), err)
	}
}
