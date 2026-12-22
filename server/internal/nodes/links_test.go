package nodes

import (
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestANodeIsListedWhileItIsLinked(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	node := h.link(laptop, nodelink.CapabilityWake, nodelink.CapabilityBattery)
	listed := h.node(laptop)
	if !listed.Connected || listed.DisconnectedAt != nil || listed.Name != laptop.DeviceName || listed.Version != "1.2.3" {
		t.Fatalf("listed %+v", listed)
	}
	node.unlink()
	h.eventually("the node is disconnected", func() bool {
		listed := h.node(laptop)
		return !listed.Connected && listed.DisconnectedAt != nil
	})
	if linked := h.registry.WithCapability(nodelink.CapabilityWake); len(linked) != 0 {
		t.Fatalf("%v is still linked", linked)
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
		if linked := h.registry.WithCapability(nodelink.CapabilityWake); len(linked) != 1 || !h.node(laptop).Connected {
			t.Fatalf("linked %v, listed %+v", linked, h.node(laptop))
		}
		previous = next
	}
	previous.unlink()
	h.eventually("the last link ends", func() bool { return !h.node(laptop).Connected })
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
		if err := <-results; err == nil {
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
		"no object":      "hello",
		"no list":        map[string]any{"capabilities": "wake"},
		"a long version": nodelink.Hello{Version: strings.Repeat("1", 1<<20)},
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
