package nodes

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestANodeIsListedWhileItIsLinked(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	node := h.link(laptop, nodelink.CapabilityWake, nodelink.CapabilityBattery)
	listed := h.node(laptop)
	if !listed.Connected || listed.DisconnectedAt != nil || listed.Name != laptop.DeviceName || listed.DisplayName != "laptop" || listed.Version != "1.2.3" {
		t.Fatalf("listed %+v", listed)
	}
	node.unlink()
	until.True(h.t, "the node is disconnected", func() bool {
		listed := h.node(laptop)
		return !listed.Connected && listed.DisconnectedAt != nil
	})
	if linked := h.registry.WithCapability(nodelink.CapabilityWake); len(linked) != 0 {
		t.Fatalf("%v is still linked", linked)
	}
}

func TestANodeHasTheNameThatTheOwnerChose(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.link(laptop)
	h.fixture.Devices.Items = []core.Device{{ID: laptop.DeviceID, Name: laptop.DeviceName, OwnName: "Reading corner"}}
	if listed := h.node(laptop); listed.DisplayName != "Reading corner" || listed.Name != laptop.DeviceName {
		t.Fatalf("listed %+v", listed)
	}
}

func TestAReconnectingNodeStaysConnected(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	previous := h.link(laptop, nodelink.CapabilityWake)
	for range 40 {
		next := h.dial(laptop)
		var racing sync.WaitGroup
		racing.Go(previous.unlink)
		if err := next.greet(nodelink.CapabilityWake); err != nil {
			t.Fatal(err)
		}
		racing.Wait()
		listed := h.node(laptop)
		if linked := h.registry.WithCapability(nodelink.CapabilityWake); len(linked) != 1 || !listed.Connected || listed.DisconnectedAt != nil {
			t.Fatalf("linked %v, listed %+v", linked, listed)
		}
		previous = next
	}
	previous.unlink()
	until.True(h.t, "the last link ends", func() bool { return !h.node(laptop).Connected })
}

func TestStartingForgetsOldLinksButNotNewOnes(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.link(laptop, nodelink.CapabilityWake)
	h.link(server, nodelink.CapabilityWake)
	h.restart()
	h.link(server, nodelink.CapabilityWake)
	h.run()
	if h.node(laptop).Connected {
		t.Error("a link from before the restart is still listed")
	}
	if !h.node(server).Connected {
		t.Error("a node that linked while the hub was starting is listed as disconnected")
	}
}

func TestALostDisconnectDoesNotKeepANodeListed(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	node := h.link(laptop, nodelink.CapabilityWake)
	h.execute("ALTER TABLE nodes RENAME TO nodes_away")
	node.unlink()
	until.True(h.t, "the hub fails to store the disconnect", func() bool {
		return strings.Contains(h.logs.String(), "store a node disconnect")
	})
	h.execute("ALTER TABLE nodes_away RENAME TO nodes")
	if h.node(laptop).Connected {
		t.Fatal("a node without a link is listed as connected")
	}
	h.restart()
	h.run()
	if listed := h.node(laptop); listed.Connected || listed.DisconnectedAt == nil {
		t.Fatalf("listed %+v after a restart", listed)
	}
}

func TestLinkedNodesAreListedFirst(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	attic := identity.Caller{DeviceID: "nATTIC3CNTRL", DeviceName: "attic.example.ts.net"}
	h.link(attic, nodelink.CapabilityWake).unlink()
	until.True(h.t, "the attic is disconnected", func() bool { return !h.node(attic).Connected })
	h.link(server, nodelink.CapabilityWake)
	h.link(laptop, nodelink.CapabilityWake)
	names := []string{}
	for _, listed := range h.list() {
		names = append(names, listed.Name)
	}
	if want := []string{laptop.DeviceName, server.DeviceName, attic.DeviceName}; !slices.Equal(names, want) {
		t.Fatalf("listed %v, want %v", names, want)
	}
}

func TestANodeDoesNotHoldUpAnother(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.link(server, nodelink.CapabilityWake).unlink()
	until.True(h.t, "the server is disconnected", func() bool { return h.node(server).DisconnectedAt != nil })
	leaving := h.link(laptop, nodelink.CapabilityWake)

	blocker, err := h.fixture.Dependencies.Database.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = blocker.Rollback(context.WithoutCancel(t.Context())) }()
	if _, err := blocker.Exec(t.Context(), "SELECT 1 FROM nodes WHERE id = $1 FOR UPDATE", server.DeviceID); err != nil {
		t.Fatal(err)
	}
	stuck := h.dial(server)
	answered := make(chan error, 1)
	go func() { answered <- stuck.greet(nodelink.CapabilityWake) }()
	until.True(h.t, "the greeting of the server is stuck", func() bool {
		var waiting int
		err := h.fixture.Dependencies.Database.QueryRow(t.Context(),
			"SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'").Scan(&waiting)
		return err == nil && waiting > 0
	})

	leaving.unlink()
	until.True(h.t, "the laptop is disconnected", func() bool { return h.node(laptop).DisconnectedAt != nil })
	h.link(laptop, nodelink.CapabilityWake)
	select {
	case err := <-answered:
		t.Fatalf("the laptop had to wait for the server, which got %v", err)
	default:
	}
	if !h.node(laptop).Connected {
		t.Error("the laptop is not listed as connected")
	}
	if err := blocker.Rollback(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := until.Received(t, answered); err != nil {
		t.Fatalf("the server could not link after the wait: %v", err)
	}
}

func TestAWaitingGreetingEndsWithItsLink(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	release, err := h.service.turns.take(t.Context(), laptop.DeviceID)
	if err != nil {
		t.Fatal(err)
	}
	node := h.dial(laptop)
	const greetings = 8
	results := make(chan error, greetings)
	for range greetings {
		go func() { results <- node.greet(nodelink.CapabilityWake) }()
	}
	for range greetings - 1 {
		if err := until.Received(t, results); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Fatalf("a greeting beside a waiting one got %v, want invalid", err)
		}
	}
	node.unlink()
	if err := until.Received(t, results); err == nil {
		t.Fatal("the waiting greeting was accepted")
	}
	until.True(h.t, "the hub closes the link", func() bool { return strings.Contains(h.logs.String(), "node link closed") })
	release()
	if listed := h.list(); len(listed) != 0 {
		t.Fatalf("a closed link was listed: %+v", listed)
	}
}

func TestAReplacedLinkSaysSo(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.link(laptop, nodelink.CapabilityWake)
	second := h.link(laptop, nodelink.CapabilityWake)
	until.True(h.t, "the hub says why the first link ended", func() bool {
		return strings.Count(h.logs.String(), errReplaced.Error()) == 1
	})
	second.unlink()
	until.True(h.t, "the second link ends for another reason", func() bool {
		return strings.Count(h.logs.String(), "node link closed") == 2
	})
	if count := strings.Count(h.logs.String(), errReplaced.Error()); count != 1 {
		t.Fatalf("%d links were called replaced, want 1", count)
	}
}

func TestHelloIsAcceptedOnce(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	node := h.dial(laptop)
	const greetings = 8
	results := make(chan error, greetings)
	for range greetings {
		go func() { results <- node.greet(nodelink.CapabilityWake) }()
	}
	accepted := 0
	for range greetings {
		if err := until.Received(t, results); err == nil {
			accepted++
		} else if !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Errorf("greet() = %v, want invalid", err)
		}
	}
	if accepted != 1 {
		t.Fatalf("%d greetings were accepted", accepted)
	}
}

func TestABrokenHelloIsRefused(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	node := h.dial(laptop)
	for name, hello := range map[string]any{
		"no object":                       "hello",
		"no list":                         map[string]any{"capabilities": "wake"},
		"a long version":                  nodelink.Hello{Version: strings.Repeat("1", 1<<20)},
		"a version that cannot be stored": nodelink.Hello{Version: "1.2\x003"},
		"an os that cannot be stored":     nodelink.Hello{OS: "\x00"},
		"an arch that cannot be stored":   nodelink.Hello{Arch: "arm64\x00"},
		"a long list":                     nodelink.Hello{Capabilities: make([]nodelink.Capability, 1<<20)},
	} {
		if err := node.peer.Call(t.Context(), nodelink.MethodHello, hello, nil); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Errorf("%s: %v, want invalid", name, err)
		}
	}
	if listed := h.list(); len(listed) != 0 {
		t.Fatalf("listed %+v", listed)
	}
	if err := node.greet(nodelink.CapabilityWake); err != nil {
		t.Fatalf("a correct hello after broken ones: %v", err)
	}
}

func TestOnlyAKnownDeviceMayLink(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.callers.Store(laptop.DeviceID, laptop)
	h.callers.Store("nameless", identity.Caller{Login: "me@example.com", DeviceName: "laptop.example.ts.net"})
	for name, header := range map[string]http.Header{
		"an unknown caller":      {},
		"a device without an id": {"Test-Caller": {"nameless"}},
		"a browser":              {"Test-Caller": {laptop.DeviceID}, "Origin": {h.url}},
	} {
		connection, response, err := websocket.Dial(t.Context(), h.url+"/nodes/link", &websocket.DialOptions{HTTPHeader: header})
		if err == nil {
			_ = connection.CloseNow()
			t.Fatalf("%s was linked", name)
		}
		if response == nil || response.StatusCode != http.StatusForbidden {
			t.Fatalf("%s got %v", name, err)
		}
	}
}
