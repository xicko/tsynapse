package jobs

import (
	"testing"
	"time"
)

func (h *harness) wantPlanned(want ...string) {
	h.t.Helper()
	h.agents.mutex.Lock()
	defer h.agents.mutex.Unlock()
	noted := h.agents.planned
	h.agents.planned = nil
	if len(noted) != len(want) {
		h.t.Fatalf("noted %+v, want %q", noted, want)
	}
	for index, one := range noted {
		if one.NodeID+one.SessionID != want[index] {
			h.t.Fatalf("noted %+v, want %q", noted, want)
		}
	}
}

func TestAScheduleForAnAgentIsNotedWhenADeviceAsksForIt(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		job := hub.create(often("0 21 * * *", newPrompt(nil), nil))
		hub.wantPlanned("node-1")
		hub.change(job.ID, map[string]any{"parameters": map[string]any{"agent": sessionPrompt()}})
		hub.wantPlanned(knownSession)
		hub.runNow(job.ID)
		hub.wantPlanned(knownSession)
		hub.sleep(time.Minute)
		hub.agents.finish()

		hub.pass(2 * time.Hour)
		hub.wantSent("go on", "go on")
		hub.wantPlanned()
		hub.create(reminder("Break", "0 9 * * *"))
		hub.wantPlanned()
	})
}
