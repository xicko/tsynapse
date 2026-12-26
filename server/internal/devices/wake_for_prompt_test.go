package devices

import (
	"errors"
	"net/http"
	"slices"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) wakeForPrompt(maker identity.Caller) error {
	b.t.Helper()
	return b.service.WakeForPrompt(identity.WithCaller(b.t.Context(), maker), serverID)
}

func (b *bench) wantNotWoken(maker identity.Caller, status int) {
	b.t.Helper()
	var refused huma.StatusError
	if err := b.wakeForPrompt(maker); !errors.As(err, &refused) || refused.GetStatus() != status {
		b.t.Fatalf("the prompt got %v, want status %d", err, status)
	}
}

func TestAPromptWakesAComputerOfItsMaker(t *testing.T) {
	t.Parallel()
	bench, wakes := newWakeBench(t, nil)
	if err := bench.wakeForPrompt(coretest.Caller); err != nil || len(wakes.take()) == 0 {
		t.Fatalf("the computer was not woken: %v", err)
	}
	if err := bench.wakeForPrompt(coretest.Caller); err != nil || len(wakes.take()) != 0 {
		t.Fatalf("the prompt did not join the wake that runs: %v", err)
	}
	want := []coretest.AuditEntry{{Action: "agent.schedule.wake", Target: serverID, Outcome: core.Succeeded}}
	if got := bench.Audit.Entries(); !slices.Equal(got, want) {
		t.Fatalf("the audit log has %+v, want %+v", got, want)
	}
}

func TestAPromptWakesNoComputerOfAnotherPerson(t *testing.T) {
	t.Parallel()
	const second = "you@example.com"
	makers := map[string]struct {
		allowed []string
		maker   identity.Caller
	}{
		"a login that may not use the hub":  {nil, coretest.Caller},
		"the second login of the hub":       {[]string{second}, coretest.Caller},
		"a tag, which is nobody":            {[]string{second}, identity.Caller{DeviceID: laptopID, Tags: []string{"tag:server"}}},
		"a login that may not plan anymore": {nil, identity.Caller{DeviceID: otherPhoneID, Login: second}},
	}
	for name, test := range makers {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			bench := newBench(t, phone(), offline(ofOther(server())))
			bench.Nodes.Capable = map[nodelink.Capability][]string{nodelink.CapabilityWake: {laptopID}}
			bench.Nodes.Handlers[nodelink.MethodWakeSend] = func(string, any) (any, error) {
				t.Error("a computer of another person was woken")
				return nil, nil
			}
			bench.change(serverID, map[string]any{"macAddress": serverMAC})
			bench.Dependencies.Config.AllowedLogins = append(bench.Dependencies.Config.AllowedLogins, test.allowed...)
			bench.Dependencies.Config.AllowedTags = []string{"tag:server"}
			bench.start()
			bench.wantNotWoken(test.maker, http.StatusForbidden)
			if got := bench.Audit.Entries(); len(got) != 0 {
				t.Fatalf("the audit log has %+v", got)
			}
		})
	}
}

func TestAPromptObeysTheRulesForWaking(t *testing.T) {
	t.Parallel()
	bench, wakes := newWakeBench(t, nil)
	bench.Settings.Values.WakeEnabled = false
	bench.wantNotWoken(coretest.Caller, http.StatusForbidden)
	bench.Settings.Values.WakeEnabled = true

	bench.change(serverID, map[string]any{"macAddress": ""})
	bench.wantNotWoken(coretest.Caller, http.StatusUnprocessableEntity)
	bench.change(serverID, map[string]any{"macAddress": serverMAC})

	bench.Nodes.Capable = nil
	bench.wantNotWoken(coretest.Caller, http.StatusServiceUnavailable)
	if got := wakes.take(); len(got) != 0 || len(bench.Audit.Entries()) != 0 {
		t.Fatalf("a refused wake sent %q", got)
	}
}
