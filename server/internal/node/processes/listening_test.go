package processes_test

import (
	"net"
	"net/netip"
	"os"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/processes"
)

func TestThePortsOfTheGivenProgramsAreFound(t *testing.T) {
	t.Parallel()
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	place := netip.MustParseAddrPort(listener.Addr().String())
	found, err := processes.Listening(t.Context(), []processes.Member{{ID: os.Getpid()}})
	if err != nil || !slices.Contains(found, place) {
		t.Fatalf("%v listens, found %v, %v", place, found, err)
	}
	others, err := processes.Listening(t.Context(), []processes.Member{{ID: os.Getppid()}})
	if err != nil || slices.Contains(others, place) {
		t.Fatalf("another program is said to listen on %v, %v", others, err)
	}
	if none, err := processes.Listening(t.Context(), nil); err != nil || len(none) != 0 {
		t.Fatalf("nobody listens on %v, %v", none, err)
	}
}
