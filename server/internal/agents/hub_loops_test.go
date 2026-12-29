package agents

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func setsLoop(number int64, prompt string, every time.Duration) nodelink.AgentEvent {
	event := wrote(number, "/loop "+prompt, fmt.Sprint("place", number), true)
	event.SetsLoop = &nodelink.AgentLoop{Prompt: prompt, EverySeconds: int64(every / time.Second)}
	return event
}

func (b *bench) resting(first int64, events ...nodelink.AgentEvent) string {
	b.t.Helper()
	id := b.asleep()
	b.deliver(id, append(events, state(first, 1, stateWorking), state(first+1, 1, stateIdle))...)
	return id
}

func TestTheHubBeginsTheRoundsOfALoopOnTime(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.resting(7, setsLoop(6, "look at the build", 10*time.Minute))
	b.clock.advance(9 * time.Minute)
	b.runLoops()
	b.wantStarts(1)
	b.clock.advance(time.Minute)
	b.runLoops()
	round := b.wantStarts(2)
	if round.Prompt != "look at the build" || round.ResumeToken != "token" {
		t.Fatalf("the round began with %+v", round)
	}
	b.deliver(id, nodelink.AgentEvent{Number: 9, Run: 2, Kind: kindPrompt, Text: round.Prompt, MessageID: round.MessageID}, state(10, 2, stateWorking))
	b.clock.advance(25 * time.Minute)
	b.runLoops()
	b.wantStarts(2)
	b.deliver(id, state(11, 2, stateIdle))
	b.runLoops()
	b.wantStarts(3)
	if loops := b.session(id).Loops; len(loops) != 1 || loops[0].EverySeconds != 600 || loops[0].Schedule != "" || !loops[0].NextAt.After(b.clock.read()) {
		t.Fatalf("the session shows %+v", loops)
	}
}

func TestOnlyFailuresInARowEndALoop(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.resting(7, setsLoop(6, "look", 10*time.Minute))
	for round, end := range []string{stateFailed, stateFailed, stateIdle, stateFailed, stateFailed, stateIdle} {
		b.clock.advance(20 * time.Minute)
		b.runLoops()
		b.wantStarts(round + 2)
		number, run := int64(9+2*round), int64(round+2)
		b.deliver(id, state(number, run, stateWorking), state(number+1, run, end))
	}
	if loops := b.session(id).Loops; len(loops) != 1 {
		t.Fatalf("the session shows %+v, and its timeline says %q", loops, b.told(id))
	}
}

func TestTheSamePromptAgainChangesTheTimeOfItsLoop(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.resting(9, setsLoop(6, "look", 10*time.Minute), setsLoop(7, "test", 10*time.Minute), setsLoop(8, "look", time.Hour))
	loops := b.session(id).Loops
	if len(loops) != 2 || loops[0].Prompt != "test" || loops[1].EverySeconds != 3600 {
		t.Fatalf("the session shows %+v", loops)
	}
}

func TestALoopOfTheHubEndsOnTheHubAlone(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.resting(7, setsLoop(6, "look", 10*time.Minute))
	b.deliver(id, looping(9, 1))
	told := b.hearsStops(nil)
	b.stopLoop(id, b.session(id).Loops[0].ID)
	b.tellStops()
	if len(*told) != 0 || len(b.session(id).Loops) != 0 {
		t.Fatalf("the computer heard %+v, and the session shows %+v", *told, b.session(id).Loops)
	}
	b.clock.advance(time.Hour)
	b.runLoops()
	b.wantStarts(1)
	if !slices.Contains(b.told(id), "The loop ended, because "+loopStopped) {
		t.Fatalf("the timeline says %q", b.told(id))
	}
}

func TestGoingBackToTheMessageOfALoopRemovesIt(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.resting(10, wrote(6, "first", "a", true), setsLoop(7, "early", time.Hour), setsLoop(8, "late", time.Hour))
	b.rewinds(nodelink.AgentRewound{Done: true, Removed: 1})
	if done := b.rewind(id, b.sequenceOf(id, "/loop late")); !done.Rewound {
		t.Fatalf("going back gives %+v", done)
	}
	if loops := b.session(id).Loops; len(loops) != 1 || loops[0].Prompt != "early" {
		t.Fatalf("the session shows %+v", loops)
	}
}

func TestASessionHasOnlySoManyLoops(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	var events []nodelink.AgentEvent
	for number := range int64(nodelink.MostAgentLoops + 1) {
		events = append(events, setsLoop(6+number, fmt.Sprint("look at ", number), time.Hour))
	}
	id := b.resting(6+int64(len(events)), events...)
	if loops := b.session(id).Loops; len(loops) != nodelink.MostAgentLoops {
		t.Fatalf("the session has %d loops", len(loops))
	}
	if problems := b.problems(id); !slices.Contains(problems, manyLoops) {
		t.Fatalf("the timeline says %q", problems)
	}
}
