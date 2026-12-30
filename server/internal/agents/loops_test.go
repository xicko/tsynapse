package agents

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func looping(number, run int64, loops ...nodelink.AgentLoop) nodelink.AgentEvent {
	return nodelink.AgentEvent{Number: number, Run: run, Kind: "state", Loops: &nodelink.AgentLoops{Items: loops}}
}

func (b *bench) hourly(id string, wait time.Duration) nodelink.AgentLoop {
	return nodelink.AgentLoop{ID: id, Prompt: "look at the build", Schedule: "0 * * * *", EverySeconds: 3600, NextAt: b.clock.read().Add(wait)}
}

func (b *bench) ownPace(id string, wait time.Duration) nodelink.AgentLoop {
	return nodelink.AgentLoop{ID: id, Prompt: "/loop look at " + id, PacesItself: true, NextAt: b.clock.read().Add(wait)}
}

func (b *bench) runLoops() {
	b.t.Helper()
	if err := b.service.runLoops(b.t.Context()); err != nil {
		b.t.Fatal(err)
	}
}

func (b *bench) asleep(loops ...nodelink.AgentLoop) string {
	b.t.Helper()
	b.node.sendErr = nodelink.Errorf(nodelink.CodeNotFound, "the agent is not running")
	id := b.work()
	b.deliver(id, looping(4, 1, loops...), state(5, 1, stateIdle))
	return id
}

func (b *bench) told(id string) []string {
	b.t.Helper()
	var details []string
	for _, event := range b.events(id) {
		if event.Kind == "state" && event.Detail != "" {
			details = append(details, event.Detail)
		}
	}
	return details
}

func TestALoopWakesItsAgentWhenARoundIsDue(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.asleep(b.hourly("a", 2*time.Hour))
	b.clock.advance(2 * time.Hour)
	b.runLoops()
	b.wantStarts(1)
	b.clock.advance(loopGrace)
	b.runLoops()
	b.runLoops()
	again := b.wantStarts(2)
	if again.Prompt != "look at the build" || again.ResumeToken != "token" || again.MessageID == "" {
		t.Fatalf("the round began with %+v", again)
	}
	b.deliver(id, nodelink.AgentEvent{Number: 6, Run: 2, Kind: "prompt", Text: again.Prompt, MessageID: again.MessageID}, state(7, 2, stateWorking), state(8, 2, stateIdle))
	if !slices.Contains(b.told(id), loopNote) {
		t.Fatalf("the timeline does not say why the agent began: %q", b.told(id))
	}
	if !slices.ContainsFunc(b.events(id), func(event AgentEvent) bool { return event.Kind == "prompt" && event.Detail == automaticPrompt }) {
		t.Fatal("the prompt of the round looks like one of the owner")
	}
	b.clock.advance(50 * time.Minute)
	b.runLoops()
	b.wantStarts(2)
	b.clock.advance(10 * time.Minute)
	b.runLoops()
	b.wantStarts(3)
}

func TestALoopThatAgentsForgetWithTheirProcessIsKept(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.asleep(b.ownPace("tests", 30*time.Minute), b.hourly("cancelled", 40*time.Minute))
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/messages", map[string]any{"text": "hello"}).Code, http.StatusAccepted)
	b.wantStarts(2)
	b.deliver(id, state(6, 2, stateWorking), looping(7, 2), state(8, 2, stateIdle))
	b.clock.advance(time.Hour)
	b.runLoops()
	if next := b.wantStarts(3); next.Prompt != "/loop look at tests" {
		t.Fatalf("the round began with %q", next.Prompt)
	}
	b.deliver(id, state(9, 3, stateWorking), looping(10, 3), state(11, 3, stateIdle))
	b.clock.advance(3 * time.Hour)
	b.runLoops()
	b.wantStarts(3)
}

func TestAPromptThatComesOnceDoesNotComeAgainAnHourLater(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.asleep(nodelink.AgentLoop{ID: "once", Prompt: "begin the measurement", NextAt: b.clock.read().Add(time.Hour)})
	b.clock.advance(2 * time.Hour)
	b.runLoops()
	b.wantStarts(2)
	b.deliver(id, state(6, 2, stateWorking), state(7, 2, stateIdle))
	if left := b.session(id).Loops; len(left) != 0 {
		t.Fatalf("after its round the session still has %+v", left)
	}
	b.clock.advance(3 * loopTriesAgain)
	b.runLoops()
	b.wantStarts(2)
}

func TestARoundThatTheOwnerStopsEndsALoopWithItsOwnPace(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.asleep(b.ownPace("tests", 30*time.Minute))
	b.clock.advance(time.Hour)
	b.runLoops()
	b.wantStarts(2)
	stopped := state(7, 2, stateIdle)
	stopped.Interrupted = true
	b.deliver(id, state(6, 2, stateWorking), stopped)
	b.clock.advance(24 * time.Hour)
	b.runLoops()
	b.wantStarts(2)
}

func TestALoopSaysWhyItEnded(t *testing.T) {
	t.Parallel()
	for reason, end := range map[string]func(b *bench, id string){
		loopTooOld: func(b *bench, _ string) {
			b.clock.advance(loopKeptFor)
			b.runLoops()
		},
		notAllowedReason: func(b *bench, _ string) {
			b.service.mayUse = func(identity.Caller) bool { return false }
			b.clock.advance(3 * time.Hour)
			b.runLoops()
		},
		"the folder is gone": func(b *bench, _ string) {
			b.node.startErr = func(string) error { return nodelink.Errorf(nodelink.CodeNotFound, "the folder is gone") }
			b.clock.advance(3 * time.Hour)
			b.runLoops()
		},
		stoppedReason: func(b *bench, id string) {
			b.deliver(id, state(6, 1, stateStopped))
		},
		loopFailed: func(b *bench, id string) {
			for run := range int64(loopFailures) {
				b.clock.advance(3 * time.Hour)
				b.runLoops()
				b.deliver(id, state(2*run+6, run+2, stateWorking), state(2*run+7, run+2, stateFailed))
			}
		},
	} {
		t.Run(reason, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			id := b.asleep(b.hourly("a", 2*time.Hour))
			end(b, id)
			told := slices.DeleteFunc(b.told(id), func(detail string) bool { return !strings.HasPrefix(detail, "The loop ended") })
			if want := []string{"The loop ended, because " + reason}; !slices.Equal(told, want) {
				t.Fatalf("the timeline says %q, want %q", told, want)
			}
			before := len(b.starts())
			b.clock.advance(3 * time.Hour)
			b.runLoops()
			b.wantStarts(before)
		})
	}
}

func TestALoopOfARunningProgramEndsToo(t *testing.T) {
	t.Parallel()
	for reason, end := range map[string]func(b *bench){
		loopTooOld:       func(b *bench) { b.clock.advance(loopKeptFor) },
		notAllowedReason: func(b *bench) { b.service.mayUse = func(identity.Caller) bool { return false } },
	} {
		t.Run(reason, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			var stopped []nodelink.AgentLoop
			b.fixture.Nodes.Handlers[nodelink.MethodAgentStopLoops] = func(_ string, parameters any) (any, error) {
				asked, _ := parameters.(nodelink.AgentStopLoops)
				stopped = append(stopped, asked.Items...)
				return nil, nil
			}
			id := b.work()
			b.deliver(id, looping(4, 1, b.hourly("a", 30*time.Minute)), state(5, 1, stateIdle))
			b.runLoops()
			if len(b.session(id).Loops) != 1 {
				t.Fatal("the loop ended too early")
			}
			end(b)
			b.deliver(id, looping(6, 1, b.hourly("a", 30*time.Minute)))
			b.runLoops()
			if err := b.service.tellAllStoppedLoops(t.Context()); err != nil {
				t.Fatal(err)
			}
			if len(b.session(id).Loops) > 0 || len(stopped) != 1 || stopped[0].ID != "a" || !slices.Contains(b.told(id), "The loop ended, because "+reason) {
				t.Fatalf("the session has %+v, the computer stopped %+v", b.session(id).Loops, stopped)
			}
		})
	}
}

func TestALoopWaitsForItsComputer(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.asleep(b.hourly("a", 2*time.Hour))
	b.linked()
	b.clock.advance(12 * time.Hour)
	b.runLoops()
	b.wantStarts(1)
	b.linked(workshop)
	b.comesBack()
	b.runLoops()
	b.wantStarts(1)
	b.clock.advance(loopGrace)
	b.runLoops()
	b.runLoops()
	b.wantStarts(2)
}

func TestAStoppedFleetDoesNotWakeAgainForALoop(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	resting, broken := b.asleep(b.hourly("a", 2*time.Hour)), b.asleep(b.hourly("b", 2*time.Hour))
	b.deliver(broken, state(6, 1, stateWorking), state(7, 1, stateFailed))
	starts := len(b.starts())
	if answer := b.stopAll(); answer.Stopped != 2 {
		t.Fatalf("the hub answers %+v", answer)
	}
	for _, id := range []string{resting, broken} {
		b.wantState(id, stateStopped)
		if told := b.told(id); !slices.Contains(told, "The loop ended, because "+stoppedReason) {
			t.Fatalf("the timeline says %q", told)
		}
	}
	b.deliver(resting, looping(6, 1, b.hourly("a", time.Hour)))
	b.clock.advance(3 * time.Hour)
	b.runLoops()
	b.wantStarts(starts)
	if again := b.stopAll(); again.Stopped != 0 {
		t.Fatalf("a second press stopped %d agents", again.Stopped)
	}
}

func TestALoopGoesBackWithTheConversation(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.asleep()
	early, late := b.ownPace("early", 2*time.Hour), b.ownPace("late", time.Hour)
	b.deliver(id,
		wrote(6, "set the first", "a", true), state(7, 1, stateWorking), looping(8, 1, early), state(9, 1, stateIdle),
		wrote(10, "set the second", "b", true), state(11, 1, stateWorking), looping(12, 1, early, late), state(13, 1, stateIdle),
	)
	starts := len(b.starts())
	b.rewinds(nodelink.AgentRewound{Done: true, Removed: 1})
	if done := b.rewind(id, b.sequenceOf(id, "set the second")); !done.Rewound {
		t.Fatalf("going back gives %+v", done)
	}
	b.clock.advance(90 * time.Minute)
	b.runLoops()
	b.wantStarts(starts)
	b.clock.advance(time.Hour)
	b.runLoops()
	if next := b.wantStarts(starts + 1); next.Prompt != early.Prompt {
		t.Fatalf("the round began with %q", next.Prompt)
	}
}
