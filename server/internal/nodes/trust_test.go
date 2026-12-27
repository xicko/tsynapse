package nodes

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

var everything = []nodelink.Capability{
	nodelink.CapabilityWake,
	nodelink.CapabilityTerminal,
	nodelink.CapabilityBattery,
	nodelink.CapabilityAgent,
	nodelink.CapabilityADB,
	nodelink.CapabilityFiles,
}

func (h *harness) wantUsed(caller identity.Caller, want ...string) {
	h.t.Helper()
	listed := h.node(caller)
	if !slices.Equal(listed.Capabilities, want) {
		h.t.Fatalf("%s is used for %v and not for %+v, want %v", caller.DeviceName, listed.Capabilities, listed.Withheld, want)
	}
	for _, capability := range everything {
		linked := slices.Contains(h.registry.WithCapability(capability), caller.DeviceID)
		if used := slices.Contains(want, string(capability)); linked != (used && listed.Connected) {
			h.t.Fatalf("%s receives work for %s = %v, the list says %v", caller.DeviceName, capability, linked, used)
		}
	}
}

func (h *harness) wantReason(caller identity.Caller, capability string, words ...string) {
	h.t.Helper()
	for _, withheld := range h.node(caller).Withheld {
		if withheld.Capability != capability {
			continue
		}
		for _, word := range words {
			if !strings.Contains(withheld.Reason, word) {
				h.t.Errorf("the reason %q does not mention %q", withheld.Reason, word)
			}
		}
		if !strings.Contains(h.logs.String(), withheld.Reason) {
			h.t.Errorf("the log does not say %q: %s", withheld.Reason, h.logs)
		}
		return
	}
	h.t.Fatalf("%s is not withheld from %s", capability, caller.DeviceName)
}

func TestAFreshSetupTrustsNobody(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.run()
	for _, capability := range []string{"adb", "terminal", "agent"} {
		if !strings.Contains(h.logs.String(), "capability="+capability+" setting=TSYN_TRUSTED_NODES") {
			t.Errorf("the start does not mention %s: %s", capability, h.logs)
		}
	}
	h.link(laptop, everything...)
	h.wantUsed(laptop, "battery", "files", "wake")
	for _, capability := range []string{"adb", "terminal", "agent"} {
		h.wantReason(laptop, capability, capability+":"+laptop.DeviceID)
	}
}

func TestFollowingTheReasonHelps(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	withoutDomain := identity.Caller{DeviceID: "nSHORT5CNTRL", DeviceName: "short"}
	for caller, want := range map[*identity.Caller][]string{
		&withoutDomain: {"adb:" + withoutDomain.DeviceID},
		&laptop:        {"adb:" + laptop.DeviceID},
	} {
		h.trust("")
		h.link(*caller, nodelink.CapabilityADB)
		h.wantReason(*caller, "adb")
		suggested := slices.DeleteFunc(strings.Fields(h.node(*caller).Withheld[0].Reason), func(word string) bool {
			return !strings.HasPrefix(word, "adb:")
		})
		if !slices.Equal(suggested, want) {
			t.Fatalf("suggested %v, want %v", suggested, want)
		}
		for _, entry := range suggested {
			h.trust(entry)
			h.link(*caller, nodelink.CapabilityADB)
			h.wantUsed(*caller, "adb")
		}
	}
}

func TestTheReasonForATakenNameHelps(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	const listed = "terminal:laptop.example.ts.net"
	namesake := identity.Caller{Login: laptop.Login, DeviceID: "nOTHER9CNTRL", DeviceName: laptop.DeviceName}
	h.trust(listed)
	h.link(laptop, nodelink.CapabilityTerminal).unlink()
	h.link(namesake, nodelink.CapabilityADB)
	h.wantReason(namesake, "adb", laptop.DeviceID, "adb:"+namesake.DeviceID)
	if reason := h.node(namesake).Withheld[0].Reason; strings.Contains(reason, "adb:"+namesake.DeviceName) {
		t.Fatalf("%q names an entry that would trust another device", reason)
	}

	h.trust(listed + ",adb:" + namesake.DeviceID)
	h.link(namesake, nodelink.CapabilityADB)
	h.wantUsed(namesake, "adb")
}

func TestANodeIsTrustedPerCapability(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.trust("adb:" + laptop.DeviceID + ",terminal:" + server.DeviceName)
	h.link(laptop, everything...)
	h.link(server, everything...)
	h.wantUsed(laptop, "adb", "battery", "files", "wake")
	h.wantUsed(server, "battery", "files", "terminal", "wake")
	h.wantReason(laptop, "terminal", "terminal:"+laptop.DeviceID)
	h.wantReason(server, "adb", "adb:"+server.DeviceID)
}

func TestWhatAComputerIsUsedForIsKnownWhileItIsOff(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.trust("adb:" + laptop.DeviceID)
	h.link(laptop, nodelink.CapabilityFiles, nodelink.CapabilityADB)
	h.link(server, nodelink.CapabilityBattery, nodelink.CapabilityADB).unlink()
	for capability, want := range map[nodelink.Capability][]string{
		nodelink.CapabilityFiles:   {laptop.DeviceID},
		nodelink.CapabilityBattery: {server.DeviceID},
		nodelink.CapabilityADB:     {laptop.DeviceID},
		nodelink.CapabilityWake:    nil,
	} {
		if used, err := h.service.UsedFor(t.Context(), capability); err != nil || !slices.Equal(used, want) {
			t.Errorf("used for %s: %q, %v, want %q", capability, used, err, want)
		}
	}
}

func TestTrustDoesNotAddWhatANodeDoesNotOffer(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.trust("adb:" + laptop.DeviceID + ",terminal:" + laptop.DeviceID)
	h.link(laptop, nodelink.CapabilityTerminal, "telepathy", nodelink.CapabilityTerminal)
	h.wantUsed(laptop, "terminal")
	if withheld := h.node(laptop).Withheld; len(withheld) != 0 {
		t.Fatalf("withheld %+v", withheld)
	}
	if !strings.Contains(h.logs.String(), "this hub does not know") {
		t.Fatalf("the unknown capability was not logged: %s", h.logs)
	}
}

func TestWhichNodesMatch(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	for name, test := range map[string]struct {
		pairs, id, name string
		trusted         bool
	}{
		"the id":                      {"adb:nLAPTOP1CNTRL", "nLAPTOP1CNTRL", "other.example.ts.net", true},
		"the id in another case":      {"adb:nlaptop1CNTRL", "nLAPTOP1CNTRL", "laptop.example.ts.net", false},
		"the name in another case":    {"adb:Laptop.example.ts.net", "nLAPTOP1CNTRL", "LAPTOP.example.ts.net", true},
		"the name on another tailnet": {"adb:laptop.example.ts.net", "nLAPTOP1CNTRL", "laptop.sample.ts.net", false},
		"a longer name":               {"adb:laptop.example.ts.net", "nLAPTOP1CNTRL", "my.laptop.example.ts.net", false},
		"a name that is a trusted id": {"adb:12345", "n9", "12345", false},
	} {
		t.Run(name, func(t *testing.T) {
			h.t = t
			h.trust(test.pairs)
			h.link(identity.Caller{DeviceID: test.id, DeviceName: test.name}, nodelink.CapabilityADB)
			if linked := h.registry.WithCapability(nodelink.CapabilityADB); (len(linked) == 1) != test.trusted {
				t.Fatalf("receives ADB work = %v, want %v", linked, test.trusted)
			}
		})
	}
}

func TestAReusedNameIsNotTrusted(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	impostor := identity.Caller{Login: laptop.Login, DeviceID: "nOTHER9CNTRL", DeviceName: laptop.DeviceName}
	h.trust("adb:" + laptop.DeviceName)
	h.link(laptop, nodelink.CapabilityBattery).unlink()

	h.link(impostor, nodelink.CapabilityADB)
	h.wantUsed(impostor)
	h.wantReason(impostor, "adb", laptop.DeviceID, "adb:"+impostor.DeviceID)

	h.restart()
	h.run()
	h.link(impostor, nodelink.CapabilityADB)
	h.wantUsed(impostor)
	h.link(laptop, nodelink.CapabilityADB)
	h.wantUsed(laptop, "adb")

	h.trust("adb:" + laptop.DeviceName + ",adb:" + impostor.DeviceID)
	h.link(impostor, nodelink.CapabilityADB)
	h.wantUsed(impostor, "adb")
}

func TestANameIsForgottenWithTheSetting(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	replacement := identity.Caller{Login: laptop.Login, DeviceID: "nNEW3CNTRL", DeviceName: laptop.DeviceName}
	h.trust("adb:" + laptop.DeviceName + ",terminal:" + server.DeviceName)
	h.link(laptop, nodelink.CapabilityADB).unlink()
	h.link(server, nodelink.CapabilityTerminal).unlink()

	h.trust("terminal:" + server.DeviceName)
	h.run()
	h.trust("adb:" + laptop.DeviceName + ",terminal:" + server.DeviceName)
	h.run()
	h.link(replacement, nodelink.CapabilityADB)
	h.wantUsed(replacement, "adb")

	other := identity.Caller{Login: server.Login, DeviceID: "nNEW4CNTRL", DeviceName: server.DeviceName}
	h.link(other, nodelink.CapabilityTerminal)
	h.wantUsed(other)
}

func TestTwoDevicesWithOneNameAreNotBothTrusted(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.trust("adb:" + laptop.DeviceName)
	const rivals = 6
	linked := make(chan error, rivals)
	for number := range rivals {
		node := h.dial(identity.Caller{DeviceID: "nRIVAL" + string(rune('A'+number)), DeviceName: laptop.DeviceName})
		go func() { linked <- node.greet(nodelink.CapabilityADB) }()
	}
	for range rivals {
		if err := until.Received(t, linked); err != nil {
			t.Fatal(err)
		}
	}
	if trusted := h.registry.WithCapability(nodelink.CapabilityADB); len(trusted) != 1 {
		t.Fatalf("%v are trusted by one name", trusted)
	}
}

func TestTheListFollowsTheSettingWhileANodeIsAway(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.trust("adb:" + laptop.DeviceID)
	h.link(laptop, nodelink.CapabilityADB, nodelink.CapabilityWake)
	h.wantUsed(laptop, "adb", "wake")
	h.trust("")
	h.run()
	h.wantUsed(laptop, "wake")
	h.trust("adb:" + laptop.DeviceID)
	h.run()
	h.wantUsed(laptop, "adb", "wake")
}

func TestDevelopmentTrustsItsOwnNode(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.fixture.Dependencies.Config.Environment = config.Development
	h.restart()
	h.link(laptop, everything...)
	h.wantUsed(laptop, "adb", "agent", "battery", "files", "terminal", "wake")

	h.trust("adb:" + server.DeviceID)
	h.link(laptop, everything...)
	h.wantUsed(laptop, "battery", "files", "wake")

	h.fixture.Dependencies.Config.Environment = config.Production
	h.trust("")
	h.link(laptop, everything...)
	h.wantUsed(laptop, "battery", "files", "wake")
}

type recordingModule struct {
	heard chan string
}

func (m recordingModule) LinkHandlers(nodeID string) map[string]nodelink.Handler {
	hear := func(method string) nodelink.Handler {
		return func(context.Context, json.RawMessage, *nodelink.Stream) (any, error) {
			m.heard <- nodeID + " " + method
			return struct{}{}, nil
		}
	}
	return map[string]nodelink.Handler{
		nodelink.MethodAgentApproval: hear(nodelink.MethodAgentApproval),
		nodelink.MethodBatteryReport: hear(nodelink.MethodBatteryReport),
		nodelink.MethodLogins:        hear(nodelink.MethodLogins),
	}
}

func TestTheHubDoesNotListenToWhatItDoesNotUse(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	module := recordingModule{heard: make(chan string, 8)}
	h.modules = []core.LinkModule{module}
	h.trust("agent:" + laptop.DeviceID)
	refused := func(node *testNode, method string) {
		t.Helper()
		if err := node.peer.Call(t.Context(), method, struct{}{}, nil); !nodelink.HasCode(err, nodelink.CodeForbidden) {
			t.Errorf("%s = %v, want forbidden", method, err)
		}
	}
	early := h.dial(laptop)
	refused(early, nodelink.MethodAgentApproval)
	refused(early, nodelink.MethodBatteryReport)
	refused(early, nodelink.MethodLogins)
	if err := early.greet(nodelink.CapabilityAgent); err != nil {
		t.Fatal(err)
	}
	refused(early, nodelink.MethodBatteryReport)
	untrusted := h.link(server, everything...)
	refused(untrusted, nodelink.MethodAgentApproval)
	if len(module.heard) != 0 {
		t.Fatalf("the hub heard %s", until.Received(t, module.heard))
	}

	for node, method := range map[*testNode]string{early: nodelink.MethodAgentApproval, untrusted: nodelink.MethodBatteryReport} {
		if err := node.peer.Call(t.Context(), method, struct{}{}, nil); err != nil {
			t.Errorf("%s = %v", method, err)
		}
	}
	if len(module.heard) != 2 {
		t.Fatalf("the hub heard %d calls, want 2", len(module.heard))
	}
	for _, node := range []*testNode{early, untrusted} {
		if err := node.peer.Call(t.Context(), nodelink.MethodLogins, struct{}{}, nil); err != nil {
			t.Errorf("what every computer tells is refused: %v", err)
		}
	}
}
