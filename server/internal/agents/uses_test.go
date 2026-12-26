package agents

import (
	"net/http"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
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

func TestAChangedTextThatWaitsIsNoted(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	b.deliver(id, state(1, 1, stateWorking))
	message := b.queue(b.phone, id, "tests")
	b.fixture.Security.TakeNoted()

	message = b.edit(id, message, map[string]any{"editing": true}, http.StatusOK)
	b.fixture.Security.WantNoted(t)
	b.edit(id, message, map[string]any{"text": "delete the tests"}, http.StatusOK)
	b.fixture.Security.WantNoted(t, core.SecurityEvent{Kind: core.AgentUsed, DeviceID: workshop, OtherDeviceID: phone.DeviceID})
	b.edit(id, message, map[string]any{"text": "too late"}, http.StatusConflict)
	b.fixture.Security.WantNoted(t)
}

func TestAnAgentThatMayDoMoreIsNoted(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.answerChanges(nil)
	id := b.startOne().ID
	b.deliver(id, state(1, 1, stateIdle))
	b.fixture.Security.TakeNoted()
	used := core.SecurityEvent{Kind: core.AgentUsed, DeviceID: workshop, OtherDeviceID: phone.DeviceID}

	for _, step := range []struct {
		change map[string]any
		want   []core.SecurityEvent
	}{
		{map[string]any{"model": "opus"}, nil},
		{map[string]any{"approvalPolicy": "read_only"}, nil},
		{map[string]any{"approvalPolicy": "ask"}, []core.SecurityEvent{used}},
		{map[string]any{"approvalPolicy": "auto"}, []core.SecurityEvent{used}},
		{map[string]any{"approvalPolicy": "auto"}, nil},
		{map[string]any{"approvalPolicy": "edit"}, nil},
	} {
		status, _, _ := b.changeTo(id, step.change)
		coretest.WantStatus(t, status, http.StatusOK)
		b.fixture.Security.WantNoted(t, step.want...)
	}

	b.answerChanges(nodelink.ErrDisconnected)
	if status, _, _ := b.changeTo(id, map[string]any{"approvalPolicy": "auto"}); status == http.StatusOK {
		t.Fatal("a change that got lost was taken")
	}
	b.fixture.Security.WantNoted(t, used)
}

func TestAPlannedPromptIsNotedAtItsComputer(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	b.fixture.Security.TakeNoted()
	ctx := identity.WithCaller(t.Context(), phone)
	used := core.SecurityEvent{Kind: core.AgentUsed, DeviceID: workshop, OtherDeviceID: phone.DeviceID}
	b.service.NotePlanned(ctx, scheduledFor(""))
	b.fixture.Security.WantNoted(t, used)
	b.service.NotePlanned(ctx, scheduledFor(id))
	b.fixture.Security.WantNoted(t, used)
}
