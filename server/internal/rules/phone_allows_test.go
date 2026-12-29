package rules

import (
	"net/http"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/wording"
)

func TestARuleThatStartsAnAgentNeedsThePhone(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	startThere := core.Action{Kind: core.ActionStartAgent, DeviceID: deskID, Task: "tidy up"}
	b.actions.names[startThere] = wording.AsIs("an agent")
	b.Consents.Phones = []string{phoneID}
	wanted := map[string]any{"name": "Tidy", "trigger": deskOn, "actions": []core.Action{startThere}, "enabled": true}
	coretest.WantStatus(t, b.api.Post("/rules", wanted).Code, http.StatusForbidden)
	if asked := b.Consents.Asked(); len(asked) != 1 || asked[0].Detail != "tidy up" {
		t.Fatalf("the phone is asked %+v", asked)
	}
	owner := coretest.Caller
	owner.DeviceID = deskID
	coretest.WantStatus(t, b.serve(owner).Post("/rules", wanted).Code, http.StatusCreated)
	rule := b.create("Wake", deskOff, wakeDesk)

	change := func(rule Rule, change map[string]any, status int) {
		t.Helper()
		coretest.WantStatus(t, b.api.Patch("/rules/"+rule.ID, change).Code, status)
	}
	change(rule, map[string]any{"actions": []core.Action{wakeDesk, startThere}}, http.StatusForbidden)
	owner.DeviceID = phoneID
	response := b.serve(owner).Patch("/rules/"+rule.ID, map[string]any{"actions": []core.Action{startThere}})
	coretest.WantStatus(t, response.Code, http.StatusOK)
	change(rule, map[string]any{"actions": []core.Action{startThere, sayUrgent}, "trigger": deskOff}, http.StatusOK)
	change(rule, map[string]any{"trigger": comesHome}, http.StatusForbidden)
	change(rule, map[string]any{"enabled": false}, http.StatusOK)
}
