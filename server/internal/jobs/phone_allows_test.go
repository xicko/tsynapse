package jobs

import (
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

func TestTheHubAsksThePhoneForAPlannedAgent(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		needPhone := func(refusal error) { hub.agents.set(func() { hub.agents.needsPhone = refusal }) }
		refused := huma.Error403Forbidden("only your phone can approve this")
		planned := onceAt("2026-07-01T21:51:00Z", newPrompt(nil))
		needPhone(refused)
		coretest.WantStatus(t, hub.api.Post("/jobs", planned).Code, http.StatusForbidden)
		if asked := hub.agents.asked; len(asked) != 1 || asked[0].Text != "check the logs" || asked[0].Maker.DeviceID != coretest.Caller.DeviceID {
			t.Fatalf("asked for %+v", asked)
		}
		needPhone(nil)
		job := hub.create(planned)
		needPhone(refused)
		hub.change(job.ID, map[string]any{"name": "Logs"})
		hub.change(job.ID, map[string]any{"parameters": map[string]any{"agent": job.Parameters.Agent}})
		other := map[string]any{"parameters": map[string]any{"agent": newPrompt(map[string]any{"text": "remove the logs"})}}
		coretest.WantStatus(t, hub.api.Patch("/jobs/"+job.ID, other).Code, http.StatusForbidden)
		hub.sleepUntil("2026-07-01T21:51:01Z")
		hub.wantSent("check the logs")
	})
}
