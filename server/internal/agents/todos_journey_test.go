//go:build darwin || linux

package agents_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/agents"
	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
)

func TestAnAgentLeavesAQuestionAndHearsTheAnswer(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	computer := agenttest.Install(t)
	folder := computer.Repository("shop", nil)
	s.startNode("workshop", computer)
	for _, provider := range []string{"claude", "codex"} {
		var started agents.AgentSessionList
		coretest.WantStatus(t, s.request(http.MethodPost, "/agent-sessions", map[string]any{
			"prompt": "say ready", "approvalPolicy": "edit", "targets": []agents.AgentTarget{target("workshop", provider, folder)},
		}, &started), http.StatusCreated)
		id := started.Items[0].ID
		s.waitForState(id, "idle")
		coretest.WantStatus(t, s.say(id, `crew leave_for_owner {"kind":"question","text":"Which private colour?","choices":["Red","Blue"]}`), http.StatusAccepted)
		var page core.Page[agents.AgentTodo]
		until.True(t, "the agent leaves a question", func() bool {
			return s.get("/agent-todos?sessionId="+id, &page) == http.StatusOK && len(page.Items) > 0
		})
		s.waitForState(id, "idle")
		if len(page.Items) != 1 || page.Items[0].Text != "Which private colour?" || page.Items[0].Sequence == 0 {
			t.Fatalf("%s left %+v", provider, page.Items)
		}
		todo := page.Items[0]
		coretest.WantStatus(t, s.request(http.MethodPost, "/agent-todos/"+todo.ID+"/answer", map[string]any{"revision": todo.Revision, "choice": 1}, nil), http.StatusOK)
		until.True(t, "the agent gets the answer", func() bool {
			return slices.Contains(s.prompts(id, ""), "> Which private colour?\n\nBlue")
		})
	}
	if strings.Contains(s.log.String(), "private") {
		t.Fatal("the log holds what an agent left")
	}
}
