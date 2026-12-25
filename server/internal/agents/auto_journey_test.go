//go:build darwin || linux

package agents_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/agents"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
)

func (s *system) startAuto(prompt string, to agents.AgentTarget) agents.AgentSession {
	s.t.Helper()
	var started agents.AgentSessionList
	coretest.WantStatus(s.t, s.request(http.MethodPost, "/agent-sessions", map[string]any{
		"prompt": prompt, "approvalPolicy": "auto", "targets": []agents.AgentTarget{to},
	}, &started), http.StatusCreated)
	return started.Items[0]
}

func TestAnAutomaticAgentReachesTheOwnerOnlyWhenItsProgramAsks(t *testing.T) {
	s := newSystem(t)
	computer := agenttest.Install(t)
	s.startNode("workshop", computer)
	folder := computer.Folder("app")
	risky := `use Deploy {"command":"risky push"}`
	id := s.startAuto("use Bash {\"command\":\"make\"}\n"+strings.Repeat(risky+"\n", 4)+"say done", target("workshop", "claude", folder)).ID
	approval := s.pending(1)[0]
	if approval.Tool != "Deploy" || !agenttest.Used(t, folder, "Bash") || agenttest.Used(t, folder, "Deploy") {
		t.Fatalf("the owner was asked %+v", approval)
	}
	stopped := slices.DeleteFunc(s.timeline(id), func(event agents.AgentEvent) bool {
		return event.Detail != "stopped by Claude Code: "+agenttest.BlockedBecause
	})
	if len(stopped) != 3 {
		t.Fatalf("the timeline has %d stopped actions", len(stopped))
	}
	sent := s.current.Load().fixture.Push.Sent()
	if urgent := slices.DeleteFunc(sent, func(message core.Message) bool { return !message.Urgent }); len(urgent) != 1 || urgent[0].Data["approvalId"] != approval.ID {
		t.Fatalf("the phones got %+v", urgent)
	}
	coretest.WantStatus(t, s.decide(approval.ID, "allow"), http.StatusOK)
	s.waitForState(id, "idle")
	if !agenttest.Used(t, folder, "Deploy") {
		t.Fatal("the answer did not reach the agent")
	}
	if strings.Contains(s.log.String(), "risky") || strings.Contains(s.log.String(), agenttest.BlockedBecause) {
		t.Fatal("the log names a command")
	}
}

func TestAnAutomaticAgentStaysAutomaticAfterARestart(t *testing.T) {
	for provider, settled := range map[string]string{"claude": "  auto", "codex": "  on-request workspace-write auto_review"} {
		t.Run(provider, func(t *testing.T) {
			s := newSystem(t)
			computer := agenttest.Install(t)
			stop := s.startNode("workshop", computer)
			id := s.startAuto("say ready", target("workshop", provider, computer.Folder("app"))).ID
			s.waitForState(id, "idle")
			stop()
			s.startNode("workshop", computer)
			agenttest.Eventually(t, "the computer takes a message", func() bool { return s.say(id, "settings") == http.StatusAccepted })
			s.waitForMessage(id, settled)
			if session := s.waitForState(id, "idle"); session.ApprovalPolicy != "auto" || session.RunningPolicy != "" {
				t.Fatalf("the session is %+v", session)
			}
		})
	}
}

func TestAQueuedMessageKeepsAnAgentInAuto(t *testing.T) {
	s := newSystem(t)
	computer := agenttest.Install(t)
	s.startNode("workshop", computer)
	for _, provider := range []string{"claude", "codex"} {
		folder := computer.Folder(provider)
		id := s.startAuto("say one\nawait", target("workshop", provider, folder)).ID
		s.waitForMessage(id, "one")
		s.queue(id, "queued-auto-"+provider, "use Bash {\"command\":\"make\"}\nsay two")
		coretest.WantStatus(t, s.say(id, "say go on"), http.StatusAccepted)
		s.waitForMessage(id, "two")
		s.waitForState(id, "idle")
		if !agenttest.Used(t, folder, "Bash") {
			t.Fatalf("%s did not run the command of the queued message", provider)
		}
	}
	s.pending(0)
}
