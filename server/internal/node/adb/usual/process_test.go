package usual

import (
	"net/netip"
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

	address := netip.MustParseAddr("127.0.0.1")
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
			open = append(open, connections.ConnectionStat{Status: listens, Laddr: connections.Addr{IP: host}, Pid: int32(index + 1)})
		}
		if found := listenerAt(address, open); found != test.want {
			t.Errorf("%s: %d, want %d", name, found, test.want)
		}
	}
}
