package processes_test

import (
	"bufio"
	"context"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"slices"
	"syscall"
	"testing"

	"golang.org/x/sys/unix"

	"github.com/xicko/tsynapse/server/internal/node/processes"
)

const sharedPlace = "TSYN_TEST_SHARED_PLACE"

func listenShared(ctx context.Context, address string) (net.Listener, error) {
	sharing := net.ListenConfig{Control: func(_, _ string, socket syscall.RawConn) error {
		var refused error
		if err := socket.Control(func(descriptor uintptr) {
			refused = unix.SetsockoptInt(int(descriptor), unix.SOL_SOCKET, unix.SO_REUSEPORT, 1)
		}); err != nil {
			return err
		}
		return refused
	}}
	return sharing.Listen(ctx, "tcp", address)
}

func TestNeighbour(t *testing.T) {
	address := os.Getenv(sharedPlace)
	if address == "" {
		t.Skip("only as another program of the test below")
	}
	listener, err := listenShared(t.Context(), address)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	_, _ = os.Stdout.WriteString("listens\n")
	_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
}

func TestAPortThatAnotherProgramSharesIsLeftOut(t *testing.T) {
	t.Parallel()
	for _, address := range []string{"127.0.0.1:0", "[::1]:0", "0.0.0.0:0"} {
		listener, err := listenShared(t.Context(), address)
		if err != nil {
			t.Logf("this computer has no %s: %v", address, err)
			continue
		}
		place := netip.MustParseAddrPort(listener.Addr().String())
		place = netip.AddrPortFrom(place.Addr().Unmap(), place.Port())
		isFound := func() bool {
			found, err := processes.Listening(t.Context(), []processes.Member{{ID: os.Getpid()}})
			if err != nil {
				t.Fatal(err)
			}
			return slices.ContainsFunc(found, func(one netip.AddrPort) bool { return one.Port() == place.Port() })
		}
		if !isFound() {
			t.Errorf("%s: the own port was not found", address)
		}
		neighbour := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestNeighbour$")
		neighbour.Env = append(os.Environ(), sharedPlace+"="+place.String())
		stop, stopErr := neighbour.StdinPipe()
		said, saidErr := neighbour.StdoutPipe()
		if stopErr != nil || saidErr != nil || neighbour.Start() != nil {
			t.Fatal(stopErr, saidErr)
		}
		if line, err := bufio.NewReader(said).ReadString('\n'); err != nil || line != "listens\n" {
			t.Fatalf("%s: the other program says %q, %v", address, line, err)
		}
		if isFound() {
			t.Errorf("%s: a port that another program shares was found", address)
		}
		_ = stop.Close()
		_ = neighbour.Wait()
		_ = listener.Close()
	}
}
