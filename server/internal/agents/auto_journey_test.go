//go:build darwin || linux

package agents_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/agents"
	"github.com/xicko/tsynapse/server/internal/apart"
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
	if apart.Ran(t) {
		return
	}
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
	until.True(t, "the timeline has the three stopped actions", func() bool {
		return len(slices.DeleteFunc(s.timeline(id), func(event agents.AgentEvent) bool {
			return event.Detail != "stopped by Claude Code: "+agenttest.BlockedBecause
		})) == 3
	})
	var urgent []core.Message
	until.True(t, "the phones hear of the request", func() bool {
		urgent = slices.DeleteFunc(s.current.Load().fixture.Push.Sent(), func(message core.Message) bool { return !message.Urgent })
		return len(urgent) > 0
	})
	if len(urgent) != 1 || urgent[0].Data["approvalId"] != approval.ID {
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
	if apart.Ran(t) {
		return
	}
	for provider, settled := range map[string]string{"claude": "  auto", "codex": "  on-request workspace-write auto_review"} {
		t.Run(provider, func(t *testing.T) {
			s := newSystem(t)
			computer := agenttest.Install(t)
			stop := s.startNode("workshop", computer)
			id := s.startAuto("say ready", target("workshop", provider, computer.Folder("app"))).ID
			s.waitForState(id, "idle")
			stop()
			s.startNode("workshop", computer)
			until.True(t, "the computer takes a message", func() bool { return s.say(id, "settings") == http.StatusAccepted })
			s.waitForMessage(id, settled)
			if session := s.waitForState(id, "idle"); session.ApprovalPolicy != "auto" || session.RunningPolicy != "" {
				t.Fatalf("the session is %+v", session)
			}
		})
	}
}

func TestAQueuedMessageKeepsAnAgentInAuto(t *testing.T) {
	if apart.Ran(t) {
		return
	}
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

func TestAPlanInAutoAsksWhereTheProgramHasNoAuto(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	computer := agenttest.Install(t)
	computer.Outdate("claude")
	s.startNode("workshop", computer)
	folder := computer.Folder("app")
	job := s.schedule(time.Second, map[string]any{
		"text": "use Bash {\"command\":\"make\"}\nsay done", "nodeId": "workshop", "provider": "claude", "directory": folder, "approvalPolicy": "auto",
	})
	approval := s.pending(1)[0]
	var session agents.AgentSession
	until.True(t, "the computer tells how the session runs", func() bool {
		session = s.waitForState(approval.SessionID, "waiting")
		return session.RunningPolicy != ""
	})
	if session.ApprovalPolicy != "auto" || session.RunningPolicy != "ask" || session.WithoutAuto != "program" || agenttest.Used(t, folder, "Bash") {
		t.Fatalf("the session is %+v", session)
	}
	coretest.WantStatus(t, s.decide(approval.ID, "allow"), http.StatusOK)
	s.waitForDone(job.ID)
	if !agenttest.Used(t, folder, "Bash") {
		t.Fatal("the answer did not reach the agent")
	}
}

func TestAHandOverInAutoAsksWhereTheProgramHasNoAuto(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	for from, next := range map[string]struct{ provider, runs string }{"claude": {"codex", "edit"}, "codex": {"claude", "ask"}} {
		t.Run(from, func(t *testing.T) {
			s := newSystem(t)
			computer := agenttest.Install(t)
			computer.Outdate(next.provider)
			s.startNode("workshop", computer)
			coretest.WantStatus(t, s.request(http.MethodPut, "/agent-hand-overs/"+from, map[string]any{"target": next.provider, "enabled": true}, nil), http.StatusOK)
			first := s.startAuto("say begun\nlimit 36000", target("workshop", from, computer.Folder("app")))
			s.waitLonger("the other agent went on", func() bool { return len(s.sessions()) == 2 })
			first = s.waitForState(first.ID, "idle")
			var second agents.AgentSession
			s.waitLonger("the other agent says what it runs with", func() bool {
				second = s.waitForState(first.HandOver.ToID, "idle")
				return second.RunningPolicy != ""
			})
			if second.Provider != next.provider || second.ApprovalPolicy != "auto" || second.RunningPolicy != next.runs || second.WithoutAuto != "program" {
				t.Fatalf("the second session is %+v", second)
			}
		})
	}
}
