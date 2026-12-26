package agents

import (
	"net/http"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

func TestWhatADeviceAsksOfAnAgentIsNoted(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	from := func(deviceID string) core.SecurityEvent {
		return core.SecurityEvent{Kind: core.AgentUsed, DeviceID: workshop, OtherDeviceID: deviceID}
	}
	id := b.start(target(workshop), target(workshop))[0].ID
	b.fixture.Security.WantNoted(t, from(coretest.Caller.DeviceID))

	b.deliver(id, state(1, 1, stateWorking))
	asked := b.ask(id)
	b.fixture.Security.WantNoted(t)
	coretest.WantStatus(t, b.decide(b.phone, asked.id, "allow", ""), http.StatusOK)
	b.fixture.Security.WantNoted(t, from(phone.DeviceID))
	coretest.WantStatus(t, b.decide(b.phone, asked.id, "deny", ""), http.StatusConflict)
	b.fixture.Security.WantNoted(t)

	b.deliver(id, state(2, 1, stateIdle))
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/messages", map[string]any{"text": "and the tests"}).Code, http.StatusAccepted)
	b.fixture.Security.WantNoted(t, from(phone.DeviceID))
}
