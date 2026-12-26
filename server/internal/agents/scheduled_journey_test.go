//go:build darwin || linux

package agents_test

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/agents"
	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/jobs"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
)

const followedWithin = time.Minute

func (s *system) schedule(after time.Duration, agent map[string]any) jobs.Job {
	s.t.Helper()
	var job jobs.Job
	body := map[string]any{"kind": "agent_prompt", "runAt": time.Now().Add(after), "parameters": map[string]any{"agent": agent}}
	coretest.WantStatus(s.t, s.request(http.MethodPost, "/jobs", body, &job), http.StatusCreated)
	return job
}

func (s *system) sessions() []agents.AgentSession {
	s.t.Helper()
	var page core.Page[agents.AgentSession]
	coretest.WantStatus(s.t, s.get("/agent-sessions", &page), http.StatusOK)
	return page.Items
}

func (s *system) waitForDone(jobID string) jobs.Job {
	s.t.Helper()
	var job jobs.Job
	s.waitLonger("the job is done", func() bool {
		coretest.WantStatus(s.t, s.get("/jobs/"+jobID, &job), http.StatusOK)
		return job.Over == "done"
	})
	return job
}

func (s *system) waitLonger(what string, holds func() bool) {
	s.t.Helper()
	for deadline := time.Now().Add(followedWithin); !holds(); time.Sleep(100 * time.Millisecond) {
		if time.Now().After(deadline) {
			s.t.Fatalf("timed out waiting: %s", what)
		}
	}
}

func TestAPromptForLaterStartsOnceThoughTheHubWasOff(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	computer := agenttest.Install(t)
	s.startNode("workshop", computer)
	job := s.schedule(2*time.Second, map[string]any{
		"text": "say good night", "nodeId": "workshop", "provider": "claude", "directory": computer.Folder("app"),
	})
	s.stopHub()
	time.Sleep(3 * time.Second)
	s.startHub()
	s.waitLonger("the prompt started a session", func() bool { return len(s.sessions()) == 1 })
	s.stopHub()
	s.startHub()
	s.waitForAgents("workshop")
	done := s.waitForDone(job.ID)
	if done.LastRun == nil || done.LastRun.Status != "succeeded" || done.Parameters.Agent.Text != "" {
		t.Fatalf("the job is %+v", done)
	}
	sessions := s.sessions()
	if len(sessions) != 1 || sessions[0].ID != done.LastRun.SessionID {
		t.Fatalf("%d sessions started", len(sessions))
	}
	events := s.timeline(sessions[0].ID)
	if said := prompts(events); !slices.Equal(said, []string{"say good night"}) || !slices.Equal(messages(events), []string{"good night"}) {
		t.Fatalf("the agent got %q and said %q", said, messages(events))
	}
}

func TestAPromptForASessionThatWorksComesAfterItsTurn(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	computer := agenttest.Install(t)
	s.startNode("workshop", computer)
	id := s.start("say ready\nawait", agents.AgentTarget{NodeID: "workshop", Provider: "claude", Directory: computer.Folder("app")})[0].ID
	until.True(t, "the agent waits", func() bool { return slices.Contains(messages(s.timeline(id)), "ready") })
	job := s.schedule(time.Second, map[string]any{"text": "say later", "sessionId": id})
	until.True(t, "the prompt waits for the turn", func() bool { return len(s.queued(id).Items) == 1 })
	coretest.WantStatus(t, s.say(id, "say done"), http.StatusAccepted)
	s.waitForDone(job.ID)
	if said := messages(s.timeline(id)); !slices.Equal(said, []string{"ready", "done", "later"}) {
		t.Fatalf("the agent said %q", said)
	}
}

func TestAPromptWaitsUntilItsComputerIsBack(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	computer := agenttest.Install(t)
	stop := s.startNode("workshop", computer)
	stop()
	job := s.schedule(time.Second, map[string]any{
		"text": "say back", "nodeId": "workshop", "provider": "codex", "directory": computer.Folder("app"),
	})
	until.True(t, "the run waits", func() bool {
		var now jobs.Job
		coretest.WantStatus(t, s.get("/jobs/"+job.ID, &now), http.StatusOK)
		return now.LastRun != nil && now.LastRun.Message != ""
	})
	if started := s.sessions(); len(started) > 0 {
		t.Fatal("a session exists though its computer is off")
	}
	s.startNode("workshop", computer)
	if done := s.waitForDone(job.ID); done.LastRun.Status != "succeeded" {
		t.Fatalf("the run is %+v", done.LastRun)
	}
}
