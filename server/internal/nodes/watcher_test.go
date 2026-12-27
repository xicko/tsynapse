package nodes

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type change struct {
	nodeID       string
	hasTerminals bool
}

type watchingModule struct {
	changes chan change
	ended   chan nodelink.Capability
}

func (watchingModule) LinkHandlers(string) map[string]nodelink.Handler {
	return nil
}

func (m watchingModule) NodeChanged(_ context.Context, nodeID string, used []nodelink.Capability) {
	hasTerminals := false
	for _, capability := range used {
		hasTerminals = hasTerminals || capability == nodelink.CapabilityTerminal
	}
	m.changes <- change{nodeID: nodeID, hasTerminals: hasTerminals}
}

func (m watchingModule) TrustEnded(_ context.Context, _ string, capability nodelink.Capability) {
	m.ended <- capability
}

func (m watchingModule) want(t *testing.T, what string, hasTerminals bool) {
	t.Helper()
	select {
	case got := <-m.changes:
		if want := (change{nodeID: laptop.DeviceID, hasTerminals: hasTerminals}); got != want {
			t.Fatalf("%s: a module was told %+v, want %+v", what, got, want)
		}
	case <-time.After(patience):
		t.Fatalf("%s: no module was told", what)
	}
}

func TestModulesHearWhatAComputerIsUsedFor(t *testing.T) {
	t.Parallel()
	h := newTrustHarness(t)
	module := watchingModule{changes: make(chan change, 8), ended: make(chan nodelink.Capability, 8)}
	h.modules = []core.LinkModule{module}
	h.restart()
	node := h.link(laptop, everything...)
	module.want(t, "a link", false)
	h.wantChange(phone, http.MethodPut, laptop.DeviceID, "terminal", http.StatusNoContent)
	module.want(t, "a right that was given", true)
	if err := node.offer(nodelink.Offer{Capabilities: []nodelink.Capability{nodelink.CapabilityTerminal}}); err != nil {
		t.Fatal(err)
	}
	module.want(t, "an offer with terminals", true)
	if err := node.offer(nodelink.Offer{Capabilities: []nodelink.Capability{nodelink.CapabilityFiles}}); err != nil {
		t.Fatal(err)
	}
	module.want(t, "an offer without terminals", false)
	node.unlink()
	h.wantChange(phone, http.MethodDelete, laptop.DeviceID, "terminal", http.StatusNoContent)
	module.want(t, "a right that was withdrawn while the computer is away", false)
	h.wantChange(phone, http.MethodDelete, laptop.DeviceID, "terminal", http.StatusNoContent)
	if ended := until.Received(t, module.ended); ended != nodelink.CapabilityTerminal || len(module.ended) != 0 {
		t.Fatalf("the end of %s was told, and %d more", ended, len(module.ended))
	}
}

func TestTheTrustInARemovedComputerEnds(t *testing.T) {
	t.Parallel()
	h := newTrustHarness(t)
	module := watchingModule{changes: make(chan change, 8), ended: make(chan nodelink.Capability, 8)}
	h.modules = []core.LinkModule{module}
	h.restart()
	h.link(laptop, everything...).unlink()
	until.True(t, "the laptop is removed", func() bool {
		status, _ := h.ask(phone, http.MethodDelete, laptop.DeviceID)
		return status == http.StatusNoContent
	})
	for range permissions {
		if ended := until.Received(t, module.ended); ended == nodelink.CapabilityAgent {
			return
		}
	}
	t.Fatal("whoever keeps rules for its agents did not hear that the computer is gone")
}

func TestANodeThatDoesNotHearOfAWithdrawalLinksAgain(t *testing.T) {
	t.Parallel()
	for name, testCase := range map[string]struct {
		answer error
		stays  bool
	}{
		"it knows":     {nil, true},
		"it is older":  {nodelink.Errorf(nodelink.CodeUnknownMethod, "what?"), true},
		"it is broken": {nodelink.Errorf(nodelink.CodeInternal, "no"), false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h := newTrustHarness(t)
			node := h.dialWith(laptop, map[string]nodelink.Handler{
				nodelink.MethodTrust: func(context.Context, json.RawMessage, *nodelink.Stream) (any, error) { return nil, testCase.answer },
			})
			if err := node.greet(everything...); err != nil {
				t.Fatal(err)
			}
			h.wantChange(phone, http.MethodPut, laptop.DeviceID, "terminal", http.StatusNoContent)
			if testCase.stays {
				h.wantChange(phone, http.MethodDelete, laptop.DeviceID, "terminal", http.StatusNoContent)
				if !h.node(laptop).Connected {
					t.Fatal("the link was closed")
				}
				return
			}
			until.True(h.t, "the link is closed", func() bool { return !h.node(laptop).Connected })
		})
	}
}
