package agents

import (
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) hearsMoments() *[]string {
	var told []string
	b.service.TellMoments(func(moment core.Moment) { told = append(told, string(moment.Kind)+" on "+moment.DeviceID) })
	return &told
}

func (b *bench) turn(id string, first int64, text string, ends string) {
	b.t.Helper()
	b.deliver(id, prompted(first, text), state(first+1, 1, stateWorking), state(first+2, 1, ends))
}

func TestAnAgentThatIsDoneIsTold(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	told := b.hearsMoments()
	id := b.startOne().ID
	b.turn(id, 1, "build it", stateIdle)
	if want := []string{"agent-done on " + workshop}; !slices.Equal(*told, want) {
		t.Fatalf("told %q, want %q", *told, want)
	}
	b.turn(id, 4, "and the rest", stateFailed)
	if len(*told) != 1 {
		t.Fatalf("an agent that failed was told as done: %q", *told)
	}
}

func TestAnAgentOfAJobIsNotTold(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	told := b.hearsMoments()
	b.planner()
	id := b.wantProgress(scheduledFor(""), core.PromptWorks, "").SessionID
	b.prompted(id, "", 1)
	b.deliver(id, state(3, 1, stateIdle))
	automatic := nodelink.AgentEvent{Number: 4, Run: 1, Kind: "prompt", Text: restartPrompt}
	b.deliver(id, automatic, state(5, 1, stateWorking), state(6, 1, stateIdle))
	if len(*told) != 0 {
		t.Fatalf("told %q", *told)
	}
	b.turn(id, 7, "now something else", stateIdle)
	if len(*told) != 1 {
		t.Fatalf("what the owner asked for later told %q", *told)
	}
}

func TestATaskOfAJobStaysOneWhenItIsHandedOver(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	told := b.hearsMoments()
	first, second := b.handedOver()
	b.deliver(second, state(1, 1, stateWorking), state(2, 1, stateIdle))
	if len(*told) != 1 {
		t.Fatalf("a task of the owner told %q", *told)
	}
	changed, err := b.fixture.Dependencies.Database.Exec(t.Context(), "UPDATE agent_events SET kind = 'prompt', detail = 'scheduled' WHERE session_id = $1 AND kind = 'message'", first)
	if err != nil || changed.RowsAffected() == 0 {
		t.Fatalf("no word of the first agent became a task: %v", err)
	}
	b.deliver(second, state(3, 1, stateWorking), state(4, 1, stateIdle))
	if len(*told) != 1 {
		t.Fatalf("a task of a job told %q", *told)
	}
}
