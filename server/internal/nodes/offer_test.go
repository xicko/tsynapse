package nodes

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (n *testNode) offer(offered nodelink.Offer) error {
	return n.peer.Call(n.h.t.Context(), nodelink.MethodOffer, offered, nil)
}

func (h *harness) wantLacks(caller identity.Caller, want ...UnavailableCapability) {
	h.t.Helper()
	if lacks := h.node(caller).Unavailable; !slices.Equal(lacks, want) {
		h.t.Fatalf("%s lacks %+v, want %+v", caller.DeviceName, lacks, want)
	}
}

func TestANodeSaysWhatItCannotDo(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	node := h.dial(laptop)
	hello := nodelink.Hello{Version: "1.2.3", OS: "linux", Arch: "arm64", Capabilities: []nodelink.Capability{nodelink.CapabilityWake}, Unavailable: []nodelink.Unavailable{
		{Capability: nodelink.CapabilityFiles, Reason: "/Volumes/disk cannot be opened"},
		{Capability: nodelink.CapabilityADB, Reason: "adb\x00 was\nnot found" + strings.Repeat("ө", 1000)},
		{Capability: nodelink.CapabilityWake, Reason: "it is offered"},
		{Capability: "telepathy", Reason: "nobody knows it"},
		{Capability: nodelink.CapabilityFiles, Reason: "said twice"},
	}}
	if err := node.peer.Call(t.Context(), nodelink.MethodHello, hello, nil); err != nil {
		t.Fatal(err)
	}
	h.wantLacks(laptop,
		UnavailableCapability{Capability: "adb", Reason: "adb  was not found" + strings.Repeat("ө", longestReason-19) + "…"},
		UnavailableCapability{Capability: "files", Reason: "/Volumes/disk cannot be opened"},
	)
	node.unlink()
	h.link(laptop, nodelink.CapabilityWake)
	h.wantLacks(laptop)
}

func TestAGreetingSaysWhatTheComputerIs(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.link(laptop)
	if _, known := h.fixture.Devices.Machine(laptop.DeviceID); known {
		t.Fatal("an older node said what it is")
	}
	machine := nodelink.Machine{Kind: nodelink.KindDesktop, Model: "Mac mini M9", System: "macOS 15.8"}
	node := h.dial(laptop)
	if err := node.peer.Call(t.Context(), nodelink.MethodHello, nodelink.Hello{Version: "1.2.3", Machine: &machine}, nil); err != nil {
		t.Fatal(err)
	}
	if got, _ := h.fixture.Devices.Machine(laptop.DeviceID); got.Machine != machine || got.AppVersion != "1.2.3" {
		t.Fatalf("got %+v", got)
	}
}

func TestAnOfferChangesTheLinkThatIsOpen(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.trust("terminal:" + laptop.DeviceID)
	node := h.dialWith(laptop, map[string]nodelink.Handler{
		nodelink.MethodTerminalOpen: func(ctx context.Context, _ json.RawMessage, _ *nodelink.Stream) (any, error) {
			<-ctx.Done()
			return struct{}{}, nil
		},
	})
	if err := node.offer(nodelink.Offer{Capabilities: everything}); !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Fatalf("an offer before the hello = %v, want invalid", err)
	}
	if err := node.greet(nodelink.CapabilityTerminal, nodelink.CapabilityWake); err != nil {
		t.Fatal(err)
	}
	stream, err := h.registry.Open(t.Context(), laptop.DeviceID, nodelink.MethodTerminalOpen, nodelink.TerminalOpen{})
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	published := len(h.fixture.Events.Published())
	if err := node.offer(nodelink.Offer{Capabilities: everything}); err != nil {
		t.Fatal(err)
	}
	h.wantUsed(laptop, "battery", "files", "terminal", "wake")
	h.wantReason(laptop, "agent", "agent:"+laptop.DeviceID)
	if news := h.fixture.Events.Published()[published:]; !slices.Equal(news, []events.Type{events.NodeUpdated}) {
		t.Fatalf("published %v", news)
	}

	if err := node.offer(nodelink.Offer{
		Capabilities: []nodelink.Capability{nodelink.CapabilityTerminal},
		Unavailable:  []nodelink.Unavailable{{Capability: nodelink.CapabilityFiles, Reason: "the disk is away"}},
	}); err != nil {
		t.Fatal(err)
	}
	h.wantUsed(laptop, "terminal")
	h.wantLacks(laptop, UnavailableCapability{Capability: "files", Reason: "the disk is away"})
	if err := stream.Send(t.Context(), nodelink.TerminalInput{}); err != nil {
		t.Fatalf("the terminal that was open is gone: %v", err)
	}
	if !h.node(laptop).Connected {
		t.Fatal("the link did not stay")
	}
}

func TestTheOfferOfAReplacedLinkDoesNotCount(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	var older session
	older.service, older.caller = h.service, laptop
	older.link.Store(h.registry.Add(laptop.DeviceID, nil, nil))
	h.registry.Remove(older.link.Load())
	h.link(laptop, nodelink.CapabilityWake)
	body, err := json.Marshal(nodelink.Offer{Capabilities: everything})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := older.offer(context.WithoutCancel(t.Context()), body, nil); !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Fatalf("offer() = %v, want invalid", err)
	}
	h.wantUsed(laptop, "wake")
}
