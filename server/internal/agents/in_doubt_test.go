package agents

import (
	"context"
	"net/http"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) queuedForAnEndedAgent(answer error) string {
	b.t.Helper()
	id := b.inTurn()
	b.queue(b.phone, id, "first")
	b.refuseNext(nodelink.Errorf(nodelink.CodeNotFound, "the agent does not run"))
	b.node.startErr = func(string) error { return answer }
	b.deliver(id, state(2, 1, stateIdle))
	b.deliverAll()
	b.wantWaiting(id, "first")
	return id
}

func (b *bench) returns(id string, runs ...int64) []nodelink.AgentRun {
	b.t.Helper()
	b.serve()
	b.node.startErr = nil
	report := nodelink.AgentSync{Instance: "second", KnowsMessages: true, KnowsQueue: true, Running: []nodelink.AgentRun{}}
	for _, run := range runs {
		report.Running = append(report.Running, nodelink.AgentRun{SessionID: id, Run: run})
	}
	var result nodelink.AgentSyncResult
	if err := b.link(b.t.Context(), workshop, nodelink.MethodAgentSync, report, &result); err != nil {
		b.t.Fatal(err)
	}
	return result.Stop
}

func (b *bench) runs() []int64 {
	b.node.mutex.Lock()
	defer b.node.mutex.Unlock()
	var runs []int64
	for _, start := range b.node.started {
		runs = append(runs, start.Run)
	}
	return runs
}

func (b *bench) wantAdopted(id string, stopped []nodelink.AgentRun) {
	b.t.Helper()
	if len(stopped) != 0 {
		b.t.Fatalf("the agent that has the message must stop: %+v", stopped)
	}
	b.deliver(id, nodelink.AgentEvent{Number: 3, Run: 2, Kind: "prompt", Text: "first", MessageID: b.waiting(id)[0].ID}, state(4, 2, stateWorking), state(5, 2, stateIdle))
	b.deliverAll()
	b.wantWaiting(id)
	if runs := b.runs(); !slices.Equal(runs, []int64{1, 2}) {
		b.t.Fatalf("the agent started as %v", runs)
	}
}

func TestAnAgentThatStartedWithoutAnAnswerKeepsItsMessage(t *testing.T) {
	t.Parallel()
	for _, lost := range []error{nodelink.ErrDisconnected, context.DeadlineExceeded} {
		b := newBench(t)
		id := b.queuedForAnEndedAgent(lost)
		if stops := b.node.stops(); len(stops) != 0 {
			t.Fatalf("the hub stopped %+v without knowing if it has the message", stops)
		}
		b.wantAdopted(id, b.returns(id, 2))
	}
}

func TestAnAgentThatAnEarlierHubLeftBehindKeepsItsMessage(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.queuedForAnEndedAgent(nodelink.ErrDisconnected)
	if _, err := b.fixture.Dependencies.Database.Exec(t.Context(), "UPDATE agent_sessions SET run = 3"); err != nil {
		t.Fatal(err)
	}
	b.wantAdopted(id, b.returns(id, 2))
}

func TestAMessageGoesOutAgainWhenTheHubDiedBeforeTheAgentStarted(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.queuedForAnEndedAgent(nodelink.ErrDisconnected)
	if _, err := b.fixture.Dependencies.Database.Exec(t.Context(), "UPDATE agent_sessions SET state = 'starting', agent_idle = false"); err != nil {
		t.Fatal(err)
	}
	b.returns(id)
	b.deliverAll()
	b.wantWaiting(id)
	if runs := b.runs(); !slices.Equal(runs, []int64{1, 2, 3}) {
		t.Fatalf("the agent started as %v", runs)
	}
}

func TestAMessageWaitsUntilTheComputerHasComparedOnceWithThisHub(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.idle()
	b.linked(workshop)
	b.service.compared.Delete(workshop)
	b.say(b.phone, id, "message-1", "go on", http.StatusAccepted)
	b.wantSent()
	b.wantWaiting(id, "go on")
	b.comeBack(id)
	b.wantSent("go on")
	b.wantWaiting(id)
}

func TestAMessageForNowWaitsWhileTheComputerStillTellsOfTheLastRun(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.idle()
	b.comeBack(id)
	b.refuseNext(nodelink.Errorf(nodelink.CodeNotFound, "the agent does not run"))
	untold := true
	b.fixture.Nodes.Handlers[nodelink.MethodAgentSendNext] = func(string, any) (any, error) {
		if untold {
			return nil, nodelink.Errorf(nodelink.CodeUnavailable, "the hub does not know yet what the agent did last")
		}
		return nil, nodelink.Errorf(nodelink.CodeNotFound, "the agent does not run")
	}
	b.say(b.phone, id, "message-1", "go on", http.StatusAccepted)
	b.wantWaiting(id, "go on")
	if runs := b.runs(); !slices.Equal(runs, []int64{1}) {
		t.Fatalf("the agent started as %v", runs)
	}
	untold = false
	b.deliverAll()
	b.wantWaiting(id)
	if runs := b.runs(); !slices.Equal(runs, []int64{1, 2}) {
		t.Fatalf("the agent started as %v", runs)
	}
}
