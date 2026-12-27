package terminals

import (
	"fmt"
	"maps"
	"net/http"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
)

const agentPath = "/terminal-agents/0a1b2c3d-0000-4000-8000-%012d"

func (r *rig) agentTells(number int, state string, more map[string]any, want int) {
	r.t.Helper()
	body := map[string]any{"program": "claude", "state": state}
	maps.Copy(body, more)
	r.request(me, http.MethodPut, fmt.Sprintf(agentPath, number), body, want)
}

func (r *rig) lastTold() core.Message {
	r.t.Helper()
	sent := r.fixture.Push.Sent()
	if len(sent) == 0 {
		r.t.Fatal("nothing was sent")
	}
	return sent[len(sent)-1]
}

func TestAnAgentInATerminalIsTold(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.device = "desk"
	r.fixture.Devices.Items = []core.Device{{ID: "desk", Name: "desk.example.ts.net", OwnName: "Desk"}}
	place := map[string]any{"title": "Fix the cart", "project": "shop", "tmux": map[string]any{"sessionId": "1-2-3", "windowId": "4"}}
	for _, step := range []struct {
		state       string
		more        map[string]any
		title, body string
		urgent      bool
	}{
		{agentWaits, place, "Fix the cart", "Claude Code on Desk waits for your answer, in shop", true},
		{agentDone, map[string]any{"project": "shop"}, "shop", "Claude Code is done on Desk", false},
		{agentFailed, map[string]any{"program": "codex"}, "Codex", "Codex failed on Desk", false},
	} {
		r.agentTells(1, step.state, step.more, http.StatusNoContent)
		sent := r.lastTold()
		if sent.Title != step.title || sent.Body != step.body || sent.Urgent != step.urgent || sent.Category != agentCategory || sent.Data["nodeId"] != "desk" || sent.EndsAt.IsZero() {
			t.Errorf("%s gives %+v", step.state, sent)
		}
		if hasPlace := sent.Data["tmuxSessionId"] == "1-2-3" && sent.Data["tmuxWindowId"] == "4"; hasPlace != (step.state == agentWaits) {
			t.Errorf("%s leads to %v", step.state, sent.Data)
		}
	}
}

func TestAnAgentThatGoesOnTakesItsOwnMessageBack(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.device = "desk"
	r.agentTells(1, agentWaits, nil, http.StatusNoContent)
	key := r.lastTold().Key
	r.device = "laptop"
	r.agentTells(1, agentGoesOn, nil, http.StatusNoContent)
	r.device = "desk"
	r.agentTells(2, agentGoesOn, nil, http.StatusNoContent)
	if back := r.fixture.Push.Withdrawn(); len(back) != 0 {
		t.Fatalf("%v was taken back by another one", back)
	}
	r.agentTells(1, agentGoesOn, nil, http.StatusNoContent)
	r.agentTells(1, agentGoesOn, nil, http.StatusNoContent)
	if back := r.fixture.Push.Withdrawn(); len(back) != 1 || back[0] != key {
		t.Fatalf("%v was taken back, want %s once", back, key)
	}
}

func TestOneComputerCannotFillThePhones(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.device = "desk"
	for number := range mostAgents {
		r.agentTells(number, agentDone, nil, http.StatusNoContent)
	}
	r.agentTells(mostAgents, agentDone, nil, http.StatusTooManyRequests)
	r.agentTells(1, agentWaits, nil, http.StatusNoContent)
	r.device = "laptop"
	r.agentTells(mostAgents, agentDone, nil, http.StatusNoContent)
	r.agentTells(1, "sleeps", nil, http.StatusUnprocessableEntity)
}
