package agents

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	quietBody = "Nothing new from workshop for 20 minutes, last: Bash"
	awayBody  = "workshop is not connected, so nobody can see what the agent does"
)

func (b *bench) linked(nodeIDs ...string) {
	b.fixture.Nodes.Capable = map[nodelink.Capability][]string{nodelink.CapabilityAgent: nodeIDs}
}

func (b *bench) watch(span time.Duration) {
	b.t.Helper()
	for passed := time.Duration(0); passed < span; passed += silenceInterval {
		b.clock.advance(silenceInterval)
		if err := b.service.tellOfSilence(b.t.Context()); err != nil {
			b.t.Fatal(err)
		}
	}
}

func used(number int64, tool string) nodelink.AgentEvent {
	return nodelink.AgentEvent{Number: number, Run: 1, Kind: "tool", Tool: tool, Detail: "command: make private"}
}

func (b *bench) work() string {
	b.t.Helper()
	b.linked(workshop)
	id := b.startOne().ID
	b.deliver(id, state(1, 1, stateWorking), used(2, "Read"), used(3, "Bash"))
	return id
}

func TestAQuietTurnIsToldOnce(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.work()
	before := b.session(id)
	b.watch(quietAfter - silenceInterval)
	b.wantPushed()
	b.watch(2 * silenceInterval)
	b.wantPushed(quietBody)
	after := b.session(id)
	if after.State != stateWorking || !after.UpdatedAt.Equal(before.UpdatedAt) || after.LastTool != "Bash" || after.QuietSince == nil {
		t.Fatalf("telling about the silence changed the session to %+v", after)
	}
	if message := b.fixture.Push.Sent()[0]; message.Key != "session:"+id || message.Urgent {
		t.Fatalf("the end of the turn does not replace %+v", message)
	}
	announced := len(b.fixture.Events.Published())
	b.deliver(id, said(4, "still here"))
	if since := b.session(id).QuietSince; since != nil {
		t.Fatalf("an agent that spoke is quiet since %s", since)
	}
	if !slices.Contains(b.fixture.Events.Published()[announced:], events.AgentSessionUpdated) {
		t.Fatal("no device was told that the agent goes on")
	}
	b.watch(3 * quietAfter)
	b.wantPushed(quietBody)
	if b.session(id).QuietSince == nil {
		t.Fatal("a second silence in the same turn does not show")
	}

	b.deliver(id, state(5, 1, stateIdle))
	b.watch(3 * quietAfter)
	b.wantPushed(quietBody, "Finished on workshop")
	b.deliver(id, state(6, 1, stateWorking))
	if tool := b.session(id).LastTool; tool != "" {
		t.Fatalf("a new turn starts with the tool %q", tool)
	}
	b.watch(quietAfter + silenceInterval)
	b.wantPushed(quietBody, "Finished on workshop", "Nothing new from workshop for 20 minutes")
}

func TestAComputerThatIsAwayIsToldOnce(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.work()
	b.watch(quietAfter / 2)
	b.linked()
	b.watch(awayAfter)
	b.wantPushed()
	b.watch(2 * silenceInterval)
	b.wantPushed(awayBody)
	b.watch(5 * quietAfter)
	b.wantPushed(awayBody)

	b.linked(workshop)
	b.watch(quietAfter - silenceInterval)
	b.wantPushed(awayBody)
	b.deliver(id, said(4, "back"))
	b.watch(quietAfter + silenceInterval)
	b.wantPushed(awayBody, quietBody)
	b.linked()
	b.watch(2 * awayAfter)
	b.wantPushed(awayBody, quietBody)
}

func TestAShortBreakOfTheLinkIsNotTold(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.work()
	b.watch(quietAfter - 2*silenceInterval)
	b.linked()
	b.watch(awayAfter / 2)
	b.linked(workshop)
	b.watch(quietAfter / 2)
	b.wantPushed()
}

func TestARestartedHubTellsOfASilenceOnlyOnce(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.work()
	b.watch(quietAfter + silenceInterval)
	b.wantPushed(quietBody)
	b.serve()
	b.watch(3 * quietAfter)
	b.wantPushed(quietBody)
	b.linked()
	b.watch(awayAfter + silenceInterval)
	b.serve()
	b.watch(3 * quietAfter)
	b.wantPushed(quietBody, awayBody)
}

func TestAHubThatSleptDoesNotBlameTheAgent(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.work()
	b.watch(time.Minute)
	b.clock.advance(8 * time.Hour)
	b.watch(silenceInterval)
	b.wantPushed()
	b.watch(quietAfter)
	b.wantPushed(quietBody)
}

func TestOnlyAWorkingAgentIsQuiet(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.linked(workshop)
	asking, idle, stopped := b.startOne().ID, b.startOne().ID, b.startOne().ID
	b.deliver(asking, state(1, 1, stateWorking))
	b.deliver(idle, state(1, 1, stateWorking), state(2, 1, stateIdle))
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+stopped+"/stop").Code, http.StatusAccepted)
	b.ask(asking)
	before := b.pushed()
	b.watch(quietAfter * 3)
	b.linked()
	b.watch(quietAfter)
	if after := b.pushed(); !slices.Equal(before, after) {
		t.Fatalf("pushed %q", after[len(before):])
	}
}

type pausedNodes []string

func (p *pausedNodes) PausedNodes(context.Context) ([]string, error) { return *p, nil }

func TestAPausedAgentIsNotSilent(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	paused := pausedNodes{workshop}
	b.service.UsePauses(&paused)
	b.work()
	b.watch(3 * quietAfter)
	b.wantPushed()
	paused = nil
	b.watch(quietAfter - silenceInterval)
	b.wantPushed()
	b.watch(2 * silenceInterval)
	b.wantPushed(quietBody)
}
