package devices

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
)

type trustedHand struct{ reason string }

func (h *trustedHand) WhyNotGiver(context.Context, identity.Caller) (string, error) {
	return h.reason, nil
}

func TestOnlyATrustedDeviceLetsAgentsDoMore(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	givers := &trustedHand{}
	bench.service.UseGivers(givers)
	const refusal = "only a phone or tablet can allow this"
	for _, step := range []struct {
		wanted, refusal string
		status          int
		want            string
	}{
		{core.AgentsAllow, refusal, http.StatusForbidden, core.AgentsAsk},
		{core.AgentsAsk, refusal, http.StatusOK, core.AgentsAsk},
		{core.AgentsNever, refusal, http.StatusOK, core.AgentsNever},
		{core.AgentsAsk, refusal, http.StatusForbidden, core.AgentsNever},
		{core.AgentsAsk, "", http.StatusOK, core.AgentsAsk},
		{core.AgentsAllow, "", http.StatusOK, core.AgentsAllow},
		{core.AgentsAsk, refusal, http.StatusOK, core.AgentsAsk},
		{"always", "", http.StatusUnprocessableEntity, core.AgentsAsk},
	} {
		givers.reason = step.refusal
		response := bench.api.Patch("/devices/"+phoneID+"/config", map[string]any{"agentUse": step.wanted, "alertsEnabled": false})
		coretest.WantStatus(t, response.Code, step.status)
		found, err := bench.service.Find(t.Context(), phoneID)
		if err != nil || found.AgentUse != step.want {
			t.Fatalf("after %s it is %q, want %q (%v)", step.wanted, found.AgentUse, step.want, err)
		}
	}
	want := []coretest.AuditEntry{
		{Action: "device.agent_use.allow", Target: phoneID, Outcome: core.Refused},
		{Action: "device.agent_use.never", Target: phoneID, Outcome: core.Succeeded},
		{Action: "device.agent_use.ask", Target: phoneID, Outcome: core.Refused},
		{Action: "device.agent_use.ask", Target: phoneID, Outcome: core.Succeeded},
		{Action: "device.agent_use.allow", Target: phoneID, Outcome: core.Succeeded},
		{Action: "device.agent_use.ask", Target: phoneID, Outcome: core.Succeeded},
	}
	if got := bench.Audit.Entries(); !slices.Equal(got, want) {
		t.Fatalf("the audit log has %+v, want %+v", got, want)
	}
}

func TestAnAgentWakesADevice(t *testing.T) {
	t.Parallel()
	bench, wakes := newWakeBench(t, nil)
	if err := bench.service.WhyNotWake(t.Context(), phoneID); err == nil {
		t.Fatal("a device without a known network card can be woken")
	}
	if err := bench.service.WhyNotWake(t.Context(), "gone"); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("an unknown device: %v", err)
	}
	if err := bench.service.WhyNotWake(t.Context(), serverID); err != nil || len(wakes.take()) != 0 {
		t.Fatalf("the question whether it can be woken: %v", err)
	}
	if err := bench.service.WakeForAgent(t.Context(), serverID); err != nil || len(wakes.take()) == 0 {
		t.Fatalf("the device was not woken: %v", err)
	}
	if got, want := bench.Audit.Entries(), (coretest.AuditEntry{Action: "agent.device.wake", Target: serverID, Outcome: core.Succeeded}); !slices.Contains(got, want) || slices.ContainsFunc(got, func(entry coretest.AuditEntry) bool { return entry.Action == wakeAction }) {
		t.Fatalf("the audit log has %+v", got)
	}
}
