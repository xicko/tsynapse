//go:build darwin || linux

package agents_test

import (
	"net/http"
	"testing"

	"github.com/xicko/tsynapse/server/internal/agents"
	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/until"
)

func TestAnAnswerBringsASuggestedMessage(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	s.stopHub()
	s.suggests = true
	s.startHub()
	computer := agenttest.Install(t)
	folder := computer.Repository("shop", nil)
	s.startNode("workshop", computer)
	id := s.start("say done\nsuggest Run the tests", target("workshop", "claude", folder))[0].ID
	suggests := func(want string) {
		t.Helper()
		until.True(t, "the session suggests "+want, func() bool {
			var session agents.AgentSession
			return s.get("/agent-sessions/"+id, &session) == http.StatusOK && session.State == "idle" && session.SuggestedMessage == want
		})
	}
	suggests("Run the tests")
	coretest.WantStatus(t, s.say(id, "say again"), http.StatusAccepted)
	suggests("")
}
