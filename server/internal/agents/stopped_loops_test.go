package agents

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) hearsStops(failure error) *[]nodelink.AgentStopLoops {
	b.t.Helper()
	told := &[]nodelink.AgentStopLoops{}
	b.fixture.Nodes.Handlers[nodelink.MethodAgentStopLoops] = func(_ string, parameters any) (any, error) {
		request, _ := parameters.(nodelink.AgentStopLoops)
		*told = append(*told, request)
		return nil, failure
	}
	return told
}

func (b *bench) stopLoop(id, loopID string) {
	b.t.Helper()
	coretest.WantStatus(b.t, b.phone.Delete("/agent-sessions/"+id+"/loops/"+loopID).Code, http.StatusNoContent)
}

func (b *bench) tellStops() {
	b.t.Helper()
	if err := b.service.tellAllStoppedLoops(b.t.Context()); err != nil {
		b.t.Fatal(err)
	}
}

func TestASessionShowsItsLoops(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	later, first := b.hourly("later", 2*time.Hour), b.ownPace("first", time.Hour)
	id := b.asleep(later, first)
	loops := b.session(id).Loops
	if len(loops) != 2 || loops[0].Prompt != first.Prompt || !loops[0].PacesItself || !loops[0].NextAt.Equal(first.NextAt) || loops[1].Schedule != later.Schedule {
		t.Fatalf("the session shows %+v", loops)
	}
	first.Runs = true
	b.deliver(id, state(6, 1, stateWorking), looping(7, 1, later, first))
	now := b.session(id).Loops
	if now[0].ID != loops[0].ID || now[0].NextAt != nil {
		t.Fatalf("during its round the loop is %+v", now)
	}
	next := b.ownPace("second", 3*time.Hour)
	next.Prompt = first.Prompt
	b.deliver(id, looping(8, 1, later, next), state(9, 1, stateIdle))
	if after := b.session(id).Loops; len(after) != 2 || after[1].ID != loops[0].ID || !after[1].NextAt.Equal(next.NextAt) {
		t.Fatalf("after its round the loop is %+v", after)
	}
}

func TestALoopThatTheOwnerStopsStaysStopped(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	stopped, other := b.hourly("a", 2*time.Hour), b.hourly("b", 2*time.Hour)
	id := b.asleep(stopped, other)
	told := b.hearsStops(nil)
	b.stopLoop(id, b.session(id).Loops[0].ID)
	b.stopLoop(id, uuid.NewString())
	if len(*told) != 1 || (*told)[0].Run != 1 || len((*told)[0].Items) != 1 || (*told)[0].Items[0].ID != "a" {
		t.Fatalf("the computer heard %+v", *told)
	}
	if left := b.session(id).Loops; len(left) != 1 {
		t.Fatalf("the session shows %+v", left)
	}
	if !slices.Contains(b.told(id), "The loop ended, because "+loopStopped) {
		t.Fatalf("the timeline says %q", b.told(id))
	}
	b.tellStops()
	if len(*told) != 1 {
		t.Fatalf("the computer heard it %d times", len(*told))
	}

	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/messages", map[string]any{"text": "hello"}).Code, http.StatusAccepted)
	if start := b.wantStarts(2); len(start.StoppedLoops) != 1 || start.StoppedLoops[0].ID != "a" {
		t.Fatalf("the agent starts with %+v", start.StoppedLoops)
	}
	stopped.Stopped = true
	b.deliver(id, state(6, 2, stateWorking), looping(7, 2, stopped, other), state(8, 2, stateIdle))
	if left := b.session(id).Loops; len(left) != 1 {
		t.Fatalf("the loop came back: %+v", left)
	}
	b.deliver(id, state(9, 2, stateWorking), looping(10, 2, other), state(11, 2, stateIdle), state(12, 2, stateStopped))
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/messages", map[string]any{"text": "again"}).Code, http.StatusAccepted)
	if start := b.wantStarts(3); len(start.StoppedLoops) != 1 || start.StoppedLoops[0].ID != "b" {
		t.Fatalf("after the stop of the session the agent starts with %+v", start.StoppedLoops)
	}
}

func TestTheLoopsOfASessionDoNotFollowIntoItsFork(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	node, id := b.forks(), b.startOne().ID
	_, newest := b.twoAnswers(id)
	kept, stopped := b.hourly("kept", 2*time.Hour), b.hourly("stopped", time.Hour)
	b.deliver(id, looping(9, 1, stopped, kept))
	b.hearsStops(nil)
	b.stopLoop(id, b.session(id).Loops[0].ID)
	answer := b.forkFrom(id, newest, "another way")
	coretest.WantStatus(t, answer.Code, http.StatusCreated)
	made := coretest.Decode[AgentSession](t, answer.Body.Bytes())
	if left := node.started[0].StoppedLoops; len(left) != 2 || left[0].ID != "stopped" || left[1].ID != "kept" {
		t.Fatalf("the fork starts without the loops %+v", left)
	}
	stopped.Stopped, kept.Stopped = true, true
	b.deliver(made.ID, state(1, 1, stateWorking), looping(2, 1, stopped, kept), state(3, 1, stateIdle))
	if loops := b.session(made.ID).Loops; len(loops) != 0 {
		t.Fatalf("the fork shows %+v", loops)
	}
	if loops := b.session(id).Loops; len(loops) != 1 || loops[0].Prompt != kept.Prompt {
		t.Fatalf("the first session shows %+v", loops)
	}
}

func TestAComputerHearsLaterThatALoopWasStopped(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	loop := b.hourly("a", 2*time.Hour)
	id := b.asleep(loop)
	b.hearsStops(nodelink.ErrDisconnected)
	b.stopLoop(id, b.session(id).Loops[0].ID)
	told := b.hearsStops(nil)
	b.tellStops()
	b.tellStops()
	if len(*told) != 1 {
		t.Fatalf("the computer heard it %d times", len(*told))
	}
	b.deliver(id, looping(6, 1, loop))
	if left := b.session(id).Loops; len(left) != 0 {
		t.Fatalf("the loop came back: %+v", left)
	}
	b.tellStops()
	if len(*told) != 2 {
		t.Fatal("the computer still runs the loop, and nobody tells it")
	}
}
