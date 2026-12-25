//go:build darwin || linux

package agents_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/agents"
	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
)

func TestATaskGoesFromOneProgramToTheOther(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	computer := agenttest.Install(t)
	s.startNode("workshop", computer)
	for _, rule := range [][2]string{{"claude", "codex"}, {"codex", "claude"}} {
		wanted := map[string]any{"target": rule[1], "enabled": true}
		coretest.WantStatus(t, s.request(http.MethodPut, "/agent-hand-overs/"+rule[0], wanted, nil), http.StatusOK)
	}
	first := s.start("say begun\nlimit 36000", agents.AgentTarget{NodeID: "workshop", Provider: "claude", Directory: computer.Folder("app")})[0]
	s.waitLonger("the other agent stopped at its limit too", func() bool {
		sessions := s.sessions()
		return len(sessions) == 2 && !slices.ContainsFunc(sessions, func(session agents.AgentSession) bool { return session.Continues != "limit" })
	})
	first = s.waitForState(first.ID, "idle")
	if first.HandOver == nil || first.HandOver.ToProvider != "codex" || first.HandOver.Waits {
		t.Fatalf("the first session leads to %+v", first.HandOver)
	}
	second := s.waitForState(first.HandOver.ToID, "idle")
	if second.HandOver == nil || second.HandOver.FromID != first.ID || second.Directory != first.Directory || second.ApprovalPolicy != first.ApprovalPolicy {
		t.Fatalf("the second session is %+v with %+v", second, second.HandOver)
	}
	events := s.timeline(second.ID)
	if said := prompts(events); !slices.Equal(said, []string{second.Prompt}) || !slices.Contains(messages(events), "begun") {
		t.Fatalf("the second agent got %q and said %q", said, messages(events))
	}
	if len(s.sessions()) != 2 {
		t.Fatal("the task went back to an agent that is at its limit")
	}
}
