package nodelink

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"
)

func TestTheRegistryOnlyCallsWhatALinkCovers(t *testing.T) {
	asked := make(chan string, 4)
	answer := func(method string) Handler {
		return func(context.Context, json.RawMessage, *Stream) (any, error) {
			asked <- method
			return struct{}{}, nil
		}
	}
	hub, _ := connect(t, nil, map[string]Handler{
		MethodWakeSend:     answer(MethodWakeSend),
		MethodADBRun:       answer(MethodADBRun),
		MethodTerminalOpen: answer(MethodTerminalOpen),
		MethodVitals:       answer(MethodVitals),
	})
	registry := NewRegistry()
	registry.Add("n1", []Capability{CapabilityWake}, hub)

	if err := registry.Call(t.Context(), "n1", MethodADBRun, ADBRun{Input: "2468"}, nil); !HasCode(err, CodeUnavailable) {
		t.Fatalf("Call() = %v, want unavailable", err)
	}
	if _, err := registry.Open(t.Context(), "n1", MethodTerminalOpen, TerminalOpen{}); !HasCode(err, CodeUnavailable) {
		t.Fatalf("Open() = %v, want unavailable", err)
	}
	if err := registry.Call(t.Context(), "n1", MethodWakeSend, WakeSend{}, nil); err != nil {
		t.Fatal(err)
	}
	if first := until.Received(t, asked); first != MethodWakeSend || len(asked) != 0 {
		t.Fatalf("the node was asked for %s and %d more", first, len(asked))
	}
	if err := registry.Call(t.Context(), "n1", MethodVitals, struct{}{}, nil); err != nil {
		t.Fatalf("what every node answers needs a capability: %v", err)
	}
}

func TestEveryMethodBelongsToACapability(t *testing.T) {
	for capability, methods := range map[Capability][]string{
		CapabilityBattery:  {MethodBatteryReport},
		CapabilityWake:     {MethodWakeSend},
		CapabilityADB:      {MethodADBDevices, MethodADBConnect, MethodADBRun},
		CapabilityTerminal: {MethodTerminalOpen, MethodFileSearch, MethodFileRequest, MethodFileNotSent},
		CapabilityAgent:    {MethodAgentStart, MethodAgentSend, MethodAgentStop, MethodAgentList, MethodAgentEvents, MethodAgentSync, MethodAgentApproval},
		CapabilityFiles:    {MethodFilesExpect, MethodFilesLook, MethodFilesWaiting, MethodFilesDelivered},
	} {
		link := NewRegistry().Add("n1", []Capability{capability}, nil)
		for _, method := range append(methods, MethodVitals, MethodLogins) {
			if !link.Covers(method) {
				t.Errorf("a link with %s does not cover %s", capability, method)
			}
		}
		for _, method := range []string{"", string(capability) + "x.run", "x." + string(capability)} {
			if link.Covers(method) {
				t.Errorf("a link with %s covers %q", capability, method)
			}
		}
	}
}
