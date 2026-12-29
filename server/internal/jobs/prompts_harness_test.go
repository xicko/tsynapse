package jobs

import (
	"cmp"
	"context"
	"errors"
	"maps"
	"net/http"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/until"
)

const (
	knownSession = "0197f0a0-0000-7000-8000-000000000001"
	newSession   = "0197f0a0-0000-7000-8000-000000000002"
)

type agentsStandIn struct {
	mutex      sync.Mutex
	away       bool
	busy       bool
	gone       bool
	failure    error
	result     core.PromptState
	standing   string
	sent       []core.ScheduledPrompt
	calledOff  []string
	asked      []core.ScheduledPrompt
	needsPhone error
	planned    []core.ScheduledPrompt
	known      map[uuid.UUID]core.PromptProgress
	moved      chan struct{}
}

func (a *agentsStandIn) CheckPrompt(_ context.Context, wanted core.ScheduledPrompt) (core.CheckedPrompt, error) {
	if wanted.SessionID != "" && wanted.SessionID != knownSession {
		return core.CheckedPrompt{}, &core.RefusedPromptError{Field: "sessionId", Reason: "there is no such session"}
	}
	if wanted.SessionID != "" {
		return core.CheckedPrompt{About: "Tidy up"}, nil
	}
	a.mutex.Lock()
	defer a.mutex.Unlock()
	return core.CheckedPrompt{About: "claude in app", ApprovalPolicy: cmp.Or(wanted.ApprovalPolicy, a.standing, "ask")}, nil
}

func (a *agentsStandIn) ComputerOf(_ context.Context, wanted core.ScheduledPrompt) (string, error) {
	if wanted.SessionID == knownSession {
		return "node-2", nil
	}
	return wanted.NodeID, nil
}

func (a *agentsStandIn) NotePlanned(_ context.Context, wanted core.ScheduledPrompt) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.planned = append(a.planned, wanted)
}

func (a *agentsStandIn) DeliverPrompt(_ context.Context, wanted core.ScheduledPrompt) (core.PromptProgress, error) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	if progress, isKnown := a.known[wanted.RunID]; isKnown {
		return progress, nil
	}
	switch {
	case a.failure != nil:
		return core.PromptProgress{}, a.failure
	case a.gone:
		return core.PromptProgress{State: core.PromptFailed, Reason: "the session was deleted", Gone: true}, nil
	case a.away:
		return core.PromptProgress{State: core.PromptWaits, Reason: "the computer is not connected", Away: true, NodeID: "node-1"}, nil
	case a.busy:
		return core.PromptProgress{State: core.PromptWaits, Reason: "another agent works in this folder"}, nil
	}
	a.sent = append(a.sent, wanted)
	progress := core.PromptProgress{State: core.PromptWorks, SessionID: newSession, Sent: true}
	if wanted.SessionID != "" {
		progress.SessionID = wanted.SessionID
	}
	if a.result != "" {
		progress.State = a.result
		if a.result == core.PromptFailed {
			progress.Reason = "the agent failed"
		}
	}
	a.known[wanted.RunID] = progress
	return progress, nil
}

func (a *agentsStandIn) CallOffPrompt(_ context.Context, runID uuid.UUID, reason string) (bool, error) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	if progress, isKnown := a.known[runID]; isKnown && progress.State != core.PromptWaits {
		return false, nil
	}
	a.calledOff = append(a.calledOff, reason)
	return true, nil
}

func (a *agentsStandIn) PromptsMoved() <-chan struct{} {
	return a.moved
}

func (a *agentsStandIn) set(change func()) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	change()
}

func (a *agentsStandIn) finish() {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	for runID, progress := range a.known {
		if progress.State == core.PromptWorks {
			progress.State, progress.Reason = core.PromptFinished, ""
			a.known[runID] = progress
		}
	}
}

func (a *agentsStandIn) texts() []string {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	texts := []string{}
	for _, prompt := range a.sent {
		texts = append(texts, prompt.Text)
	}
	return texts
}

func (h *harness) wantSent(want ...string) {
	h.t.Helper()
	if got := h.agents.texts(); !slices.Equal(got, want) {
		h.t.Fatalf("sent %q, want %q", got, want)
	}
}

func (h *harness) wantRun(jobID, status, message string) JobRun {
	h.t.Helper()
	runs := h.runs(jobID)
	if len(runs) == 0 {
		h.t.Fatalf("the job did not run, want %s %q", status, message)
	}
	if runs[0].Status != status || runs[0].Message != message {
		h.t.Fatalf("the last run is %s %q, want %s %q", runs[0].Status, runs[0].Message, status, message)
	}
	return runs[0]
}

func (h *harness) wantOver(jobID, over string, runs int32) Job {
	h.t.Helper()
	job := h.read(jobID)
	if job.Over != over || job.RunsMade != runs || job.Enabled != (over == "") {
		h.t.Fatalf("over %q after %d runs and enabled %v, want %q after %d", job.Over, job.RunsMade, job.Enabled, over, runs)
	}
	return job
}

func (h *harness) wantRefused(body map[string]any, location string) {
	h.t.Helper()
	response := h.api.Post("/jobs", body)
	coretest.WantStatus(h.t, response.Code, http.StatusUnprocessableEntity)
	problem := coretest.Decode[struct {
		Errors []struct{ Location string }
	}](h.t, response.Body.Bytes())
	if len(problem.Errors) == 0 || problem.Errors[0].Location != location {
		h.t.Fatalf("refused because of %+v, want %s", problem.Errors, location)
	}
}

func newPrompt(changes map[string]any) map[string]any {
	agent := map[string]any{
		"text": "check the logs", "nodeId": "node-1", "provider": "claude", "directory": "/work/app",
	}
	maps.Copy(agent, changes)
	return agent
}

func sessionPrompt() map[string]any {
	return map[string]any{"text": "go on", "sessionId": knownSession}
}

func onceAt(moment string, agent map[string]any) map[string]any {
	return map[string]any{"kind": "agent_prompt", "runAt": moment, "parameters": map[string]any{"agent": agent}}
}

func often(schedule string, agent, limits map[string]any) map[string]any {
	body := map[string]any{"kind": "agent_prompt", "schedule": schedule, "parameters": map[string]any{"agent": agent}}
	if limits != nil {
		body["limits"] = limits
	}
	return body
}

var errNoWay = errors.New("the database is away")

func (h *harness) restart(offFor time.Duration) {
	h.t.Helper()
	h.stop()
	until.StillAfter(offFor)
	h.start()
}

func (h *harness) pass(span time.Duration) {
	h.t.Helper()
	h.sleep(time.Minute)
	h.jump(span)
	h.sleep(2 * time.Minute)
}

func onPrompts(t *testing.T, test func(hub *harness)) {
	t.Helper()
	onFakeClock(t, "2026-07-01T20:00:00Z", test)
}

func (a *agentsStandIn) NeedPhoneToSchedule(_ context.Context, wanted core.ScheduledPrompt) error {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.asked = append(a.asked, wanted)
	return a.needsPhone
}
