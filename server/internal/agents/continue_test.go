package agents

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func interrupted(number, run int64, at time.Time) nodelink.AgentEvent {
	return nodelink.AgentEvent{Number: number, Run: run, Kind: "state", State: stateFailed, Detail: "the node was shut down", Interrupted: true, At: at}
}

func (b *bench) goOn() {
	b.t.Helper()
	if err := b.service.goOn(b.t.Context()); err != nil {
		b.t.Fatal(err)
	}
}

func (b *bench) comesBack() {
	b.t.Helper()
	if err := b.link(b.t.Context(), workshop, nodelink.MethodAgentSync, nodelink.AgentSync{Instance: "second", KnowsMessages: true}, nil); err != nil {
		b.t.Fatal(err)
	}
}

func (b *bench) starts() []nodelink.AgentStart {
	b.node.mutex.Lock()
	defer b.node.mutex.Unlock()
	return slices.Clone(b.node.started)
}

func (b *bench) wantStarts(count int) nodelink.AgentStart {
	b.t.Helper()
	starts := b.starts()
	if len(starts) != count {
		b.t.Fatalf("the computer was asked for %d starts, want %d", len(starts), count)
	}
	return starts[count-1]
}

func (b *bench) problems(id string) []string {
	b.t.Helper()
	var problems []string
	for _, event := range b.events(id) {
		if event.Kind == "error" {
			problems = append(problems, event.Text)
		}
	}
	return problems
}

func TestAnInterruptedAgentGoesOnByItself(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.work()
	b.deliver(id, interrupted(4, 1, b.clock.read()))
	b.comesBack()
	if waits := b.wantState(id, stateFailed); waits.Continues != continuesRestart {
		t.Fatalf("the session does not say that it goes on: %+v", waits)
	}
	b.goOn()
	b.goOn()
	again := b.wantStarts(2)
	if again.Prompt != restartPrompt || again.ResumeToken != "token" || again.Run != 2 || again.SessionID != id || again.ApprovalPolicy != "ask" {
		t.Fatalf("the agent went on with %+v", again)
	}
	b.deliver(id, nodelink.AgentEvent{Number: 5, Run: 2, Kind: "prompt", Text: restartPrompt}, state(6, 2, stateWorking))
	if working := b.wantState(id, stateWorking); working.Continues != "" || working.Failure != "" || working.EndedAt != nil {
		t.Fatalf("the session that went on is %+v", working)
	}
	events := b.events(id)
	if !slices.ContainsFunc(events, func(event AgentEvent) bool { return event.Kind == "state" && event.Detail == restartNote }) {
		t.Fatalf("the timeline does not say that the agent went on: %+v", events)
	}
	if !slices.ContainsFunc(events, func(event AgentEvent) bool { return event.Kind == "prompt" && event.Detail == automaticPrompt }) {
		t.Fatalf("the prompt of the hub looks like one of the owner: %+v", events)
	}
	b.wantPushed()
}

func TestAnAgentStillGoesOnWhenTheAnswerToItsStartIsLost(t *testing.T) {
	t.Parallel()
	goesOnUntil := func(t *testing.T, answer error) (*bench, string) {
		t.Helper()
		b := newBench(t)
		id := b.work()
		b.deliver(id, interrupted(4, 1, b.clock.read()))
		b.comesBack()
		b.node.startErr = func(string) error { return answer }
		b.goOn()
		b.wantStarts(2)
		b.node.startErr = nil
		return b, id
	}
	t.Run("it started", func(t *testing.T) {
		t.Parallel()
		b, id := goesOnUntil(t, nodelink.ErrDisconnected)
		if stops := b.node.stops(); len(stops) != 0 {
			t.Fatalf("the hub stopped %+v without knowing if it started", stops)
		}
		if stopped := b.returns(id, 2); len(stopped) != 0 {
			t.Fatalf("the agent that went on must stop: %+v", stopped)
		}
		b.deliver(id, nodelink.AgentEvent{Number: 5, Run: 2, Kind: "prompt", Text: restartPrompt}, state(6, 2, stateWorking))
		b.goOn()
		b.wantState(id, stateWorking)
		b.wantStarts(2)
	})
	t.Run("it did not start", func(t *testing.T) {
		t.Parallel()
		b, id := goesOnUntil(t, nodelink.ErrDisconnected)
		b.returns(id)
		if waits := b.wantState(id, stateFailed); waits.Continues != continuesRestart {
			t.Fatalf("the session does not say that it goes on: %+v", waits)
		}
		b.goOn()
		b.wantStarts(3)
	})
	t.Run("the computer was too slow", func(t *testing.T) {
		t.Parallel()
		b, id := goesOnUntil(t, context.DeadlineExceeded)
		if waits := b.wantState(id, stateFailed); waits.Continues != continuesRestart {
			t.Fatalf("the session does not say that it goes on: %+v", waits)
		}
		b.goOn()
		b.wantStarts(3)
	})
}

func TestAnAgentThatWasLostInACrashGoesOn(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.work()
	b.watch(3 * time.Hour)
	b.linked()
	b.watch(45 * time.Minute)
	b.linked(workshop)
	pushed := len(b.fixture.Push.Sent())
	b.comesBack()
	b.goOn()
	b.wantStarts(2)
	b.wantState(id, stateStarting)
	if len(b.fixture.Push.Sent()) != pushed {
		t.Fatal("a crash that the agent survived was pushed")
	}
}

func TestAnAgentDoesNotGoOnAfterALongTime(t *testing.T) {
	t.Parallel()
	for name, comesBack := range map[string]func(b *bench, id string){
		"stopped with its node": func(b *bench, id string) {
			since := b.clock.read()
			b.clock.advance(2 * time.Hour)
			b.deliver(id, interrupted(4, 1, since))
		},
		"lost in a crash": func(b *bench, _ string) { b.clock.advance(2 * time.Hour) },
		"away after it was back": func(b *bench, id string) {
			b.deliver(id, interrupted(4, 1, b.clock.read()))
			b.linked()
			b.clock.advance(2 * time.Hour)
			b.goOn()
			b.linked(workshop)
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			id := b.work()
			comesBack(b, id)
			b.comesBack()
			b.goOn()
			b.wantStarts(1)
			if ended := b.wantState(id, stateFailed); ended.Continues != "" || ended.Failure == "" {
				t.Fatalf("the session is %+v", ended)
			}
			b.wantPushed("Failed on workshop")
		})
	}
}

func TestAnAgentThatEndsItsOwnNodeGoesOnTwice(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.work()
	number := int64(3)
	for run := int64(1); run <= 3; run++ {
		b.clock.advance(5 * time.Minute)
		b.deliver(id, state(number+1, run, stateWorking), interrupted(number+2, run, b.clock.read()))
		number += 2
		b.goOn()
	}
	b.wantStarts(3)
	b.wantState(id, stateFailed)
	if problems := b.problems(id); len(problems) != 1 || !strings.Contains(problems[0], interruptedMore) {
		t.Fatalf("the timeline explains %q", problems)
	}
	b.wantPushed("Failed on workshop")
}

func TestAStoppedAgentStaysStopped(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.work()
	b.deliver(id, interrupted(4, 1, b.clock.read()))
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/stop").Code, http.StatusAccepted)
	if stopped := b.wantState(id, stateStopped); stopped.Continues != "" {
		t.Fatalf("the stopped session is %+v", stopped)
	}
	other := b.startOne().ID
	b.deliver(other, state(1, 1, stateWorking))
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+other+"/stop").Code, http.StatusAccepted)
	b.deliver(other, interrupted(2, 1, b.clock.read()))
	b.comesBack()
	b.goOn()
	b.wantState(id, stateStopped)
	b.wantState(other, stateStopped)
	b.wantStarts(2)
}

func TestTheOwnerDecidesWhetherAgentsGoOn(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.fixture.Settings.Values.AgentsGoOn = false
	id := b.work()
	b.deliver(id, interrupted(4, 1, b.clock.read()))
	b.goOn()
	if ended := b.wantState(id, stateFailed); ended.Continues != "" {
		t.Fatalf("the session is %+v", ended)
	}
	b.wantStarts(1)
	b.wantPushed("Failed on workshop")
}

func TestAnInterruptionIsPushedOnceAndLate(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.work()
	b.deliver(id, interrupted(4, 1, b.clock.read()))
	b.linked()
	b.goOn()
	b.wantPushed()
	for range 3 {
		b.clock.advance(failureHeldBack)
		b.goOn()
	}
	body := "Interrupted on workshop, " + goesOnLater.String()
	b.wantPushed(body)
	b.linked(workshop)
	b.goOn()
	b.wantState(id, stateStarting)
	b.wantPushed(body)
}

func TestAMessageOfTheOwnerContinuesInsteadOfTheHub(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.work()
	b.deliver(id, interrupted(4, 1, b.clock.read()))
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/messages", map[string]any{"text": "do something else"}).Code, http.StatusAccepted)
	b.goOn()
	if started := b.wantStarts(2); started.Prompt != "do something else" {
		t.Fatalf("the agent went on with %q", started.Prompt)
	}
}

func TestAComputerThatCannotGoOnSaysWhy(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.work()
	b.deliver(id, interrupted(4, 1, b.clock.read()))
	refusal := nodelink.Errorf(nodelink.CodeUnavailable, "the computer is busy")
	b.node.startErr = func(string) error { return refusal }
	b.goOn()
	if waits := b.wantState(id, stateFailed); waits.Continues != continuesRestart {
		t.Fatalf("a computer that is not ready ended the wait: %+v", waits)
	}
	refusal = nodelink.Errorf(nodelink.CodeForbidden, "agents may not work in this folder")
	b.goOn()
	b.goOn()
	b.wantState(id, stateFailed)
	if problems := b.problems(id); len(problems) != 1 || !strings.Contains(problems[0], "agents may not work in this folder") {
		t.Fatalf("the timeline explains %q", problems)
	}
	b.wantPushed("Failed on workshop")
}
