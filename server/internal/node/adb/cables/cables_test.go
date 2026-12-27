//go:build unix

package cables

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/adb/adbtest"
	"github.com/xicko/tsynapse/server/internal/node/adb/usual"
	"github.com/xicko/tsynapse/server/internal/until"
)

const (
	plugged = "USB0123 device usb:1-1 transport_id:1"
	nobody  = "127.0.0.1:1"
)

func newServers(phone *adbtest.Phone, address string) *Servers {
	return New("", usual.At(address), func(context.Context) (string, error) { return phone.Path, nil })
}

func areReady(listed string) bool { return !strings.Contains(listed, "authorizing") }

func look(t *testing.T, servers *Servers) Seen {
	t.Helper()
	seen, err := servers.Look(t.Context(), areReady)
	if err != nil {
		t.Fatal(err)
	}
	return seen
}

func TestALookWaitsUntilAPhoneOnTheCableIsFound(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	servers := newServers(phone, nobody)
	defer servers.End()
	if seen, err := servers.See(t.Context()); err != nil || seen != (Seen{}) || servers.own.IsRunning() {
		t.Fatalf("without a look the node sees %+v, %v", seen, err)
	}
	time.AfterFunc(200*time.Millisecond, func() { phone.ListCables("USB0123 authorizing usb:1-1 transport_id:1") })
	time.AfterFunc(500*time.Millisecond, func() { phone.ListCables(plugged) })
	first := look(t, servers)
	if !strings.HasPrefix(first.Listed, plugged) || first.Server == "" {
		t.Fatalf("the look found %+v", first)
	}
	if again, err := servers.See(t.Context()); err != nil || again != first {
		t.Fatalf("after the look the node sees %+v, %v", again, err)
	}
	servers.usedAt = time.Now().Add(-usualLinger)
	servers.EndUnused(t.Context())
	if _, _, err := servers.Hold(first.Server); err == nil || servers.own.IsRunning() {
		t.Fatal("the server stays without use")
	}
	if next := look(t, servers); next.Server == first.Server {
		t.Fatal("another server has the name of the one before")
	}
}

func TestAUsualServerThatRunsIsUsed(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	phone.ListCables(plugged)
	address, stop := phone.StartUsualServer(protocolVersion)
	servers := newServers(phone, address)
	defer servers.End()
	seen := look(t, servers)
	held, release, err := servers.Hold(seen.Server)
	if err != nil || servers.own.IsRunning() || held.Environment()[0] != "ADB_SERVER_SOCKET=tcp:"+address {
		t.Fatalf("the usual server is not used, %v", err)
	}
	release()
	stop()
	deadline := time.Now().Add(until.Patience())
	for err == nil && time.Now().Before(deadline) {
		if _, release, err = servers.Hold(seen.Server); err == nil {
			release()
		}
	}
	if err == nil {
		t.Fatal("whoever comes after the usual server gets what was meant for it")
	}
}

func TestAUsualServerWithAnotherProtocolIsLeftAlone(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	phone.ListCables(plugged)
	address, _ := phone.StartUsualServer("0028")
	servers := newServers(phone, address)
	if seen, err := servers.Look(t.Context(), areReady); !errors.Is(err, ErrNotOurs) || servers.own.IsRunning() {
		t.Fatalf("the look found %+v, %v", seen, err)
	}
}

func TestTheCableIsGivenBackWhenAUsualServerComes(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	phone.ListCables(plugged)
	servers := newServers(phone, nobody)
	defer servers.End()
	seen := look(t, servers)
	_, release, err := servers.Hold(seen.Server)
	if err != nil {
		t.Fatal(err)
	}
	address, _ := phone.StartUsualServer(protocolVersion)
	servers.usual = usual.At(address)
	servers.EndUnused(t.Context())
	if !servers.own.IsRunning() {
		t.Fatal("the cable was taken away from a phone in use")
	}
	release()
	servers.EndUnused(t.Context())
	if servers.own.IsRunning() {
		t.Fatal("the node keeps the cable that another program wants")
	}
	if next := look(t, servers); next.Server == seen.Server || servers.own.IsRunning() {
		t.Fatal("the next look does not use the usual server")
	}
}
