package agents

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func limited(number int64, state string, until time.Time) nodelink.AgentEvent {
	return nodelink.AgentEvent{Number: number, Run: 1, Kind: "state", State: state, Detail: limitNote, WaitsUntil: &until}
}

func (b *bench) sends() []nodelink.AgentSend {
	b.node.mutex.Lock()
	defer b.node.mutex.Unlock()
	return slices.Clone(b.node.sent)
}

func (b *bench) wantWait(id, state string, until time.Time) {
	b.t.Helper()
	waits := b.wantState(id, state)
	if waits.Continues != continuesLimit || waits.ContinuesAt == nil || !waits.ContinuesAt.Equal(until) {
		b.t.Fatalf("the session is %+v, want one that waits until %s", waits, until)
	}
}

func (b *bench) reset() time.Time {
	return b.clock.read().Add(3 * time.Hour).Truncate(time.Second)
}

const waitsFor3Hours = "Waits on workshop, because the usage limit is reached. It continues by itself in about 3 hours"

func TestAnAgentThatWaitsByItselfIsOnlyShown(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id, resets := b.work(), b.reset()
	b.deliver(id, limited(4, stateWorking, resets))
	b.wantWait(id, stateWorking, resets)
	b.watch(3*time.Hour - time.Minute)
	b.goOn()
	b.wantPushed(waitsFor3Hours)
	b.clock.advance(5 * time.Minute)
	b.goOn()
	b.wantStarts(1)
	b.deliver(id, state(5, 1, stateWorking))
	if goesOn := b.wantState(id, stateWorking); goesOn.Continues != "" || goesOn.ContinuesAt != nil {
		t.Fatalf("the session still waits: %+v", goesOn)
	}
	b.wantPushed(waitsFor3Hours)
}

func TestAnAgentGoesOnWhenTheUsageLimitIsReset(t *testing.T) {
	t.Parallel()
	for name, isGone := range map[string]bool{"its program still runs": false, "its program is gone": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			if isGone {
				b.node.sendErr = nodelink.Errorf(nodelink.CodeNotFound, "the agent is not running")
			}
			id, resets := b.work(), b.reset()
			b.deliver(id, limited(4, stateIdle, resets))
			b.wantWait(id, stateIdle, resets)
			b.clock.advance(3*time.Hour - time.Second)
			b.goOn()
			if len(b.sends()) > 0 {
				t.Fatal("the agent went on before the reset")
			}
			b.clock.advance(spreadOver)
			b.goOn()
			b.goOn()
			sent := b.sends()
			if len(sent) != 1 || sent[0].Text != limitPrompt || sent[0].MessageID == "" {
				t.Fatalf("the agent was asked with %+v", sent)
			}
			if isGone {
				if again := b.wantStarts(2); again.Prompt != limitPrompt || again.ResumeToken != "token" || !again.GoOn {
					t.Fatalf("the agent went on with %+v", again)
				}
			}
			if goesOn := b.session(id); goesOn.Continues != "" {
				t.Fatalf("the session still waits: %+v", goesOn)
			}
			b.wantPushed(waitsFor3Hours)
		})
	}
}

func TestAMessageToAGoneProgramTellsOfTheWait(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.node.sendErr = nodelink.Errorf(nodelink.CodeNotFound, "the agent is not running")
	id, resets := b.work(), b.reset()
	b.deliver(id, limited(4, stateIdle, resets))
	b.say(b.phone, id, "message-1", "/goal", http.StatusAccepted)
	if again := b.wantStarts(2); again.Prompt != "/goal" || again.WaitsUntil == nil || !again.WaitsUntil.Equal(resets) {
		t.Fatalf("the agent went on with %+v", again)
	}
	waits := limited(6, stateIdle, resets)
	waits.Run = 2
	b.deliver(id, state(5, 2, stateWorking), waits)
	b.wantWait(id, stateIdle, resets)
	b.wantPushed(waitsFor3Hours)
}

func TestSeveralAgentsWithOneLimitArePushedOnce(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.linked(workshop)
	resets := b.reset()
	for offset := range 3 {
		id := b.startOne().ID
		b.deliver(id, state(1, 1, stateWorking), limited(2, stateIdle, resets.Add(time.Duration(offset)*time.Second)))
	}
	b.wantPushed(waitsFor3Hours)
	later := b.startOne().ID
	b.clock.advance(5 * time.Hour)
	b.deliver(later, state(1, 1, stateWorking), limited(2, stateIdle, b.reset()))
	b.wantPushed(waitsFor3Hours, waitsFor3Hours)
}

func TestAnAgentDoesNotGoOnForEver(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.work()
	number := int64(4)
	for range limitsADay + 1 {
		b.deliver(id, state(number, 1, stateWorking), limited(number+1, stateIdle, b.clock.read().Add(time.Hour)))
		number += 2
		b.clock.advance(time.Hour + spreadOver)
		b.goOn()
	}
	if sent := b.sends(); len(sent) != limitsADay {
		t.Fatalf("the agent went on %d times", len(sent))
	}
	if problems := b.problems(id); len(problems) != 1 || !strings.Contains(problems[0], limitedMore) {
		t.Fatalf("the timeline explains %q", problems)
	}
	if ended := b.wantState(id, stateIdle); ended.Continues != "" {
		t.Fatalf("the session still waits: %+v", ended)
	}
	pushed := b.fixture.Push.Sent()
	if last := pushed[len(pushed)-1].Body.String(); last != "Stopped on workshop, it did not continue by itself" {
		t.Fatalf("the last push says %q", last)
	}
}

func TestAnAgentOnAnAbsentComputerGoesOnLater(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.work()
	b.deliver(id, limited(4, stateIdle, b.reset()))
	b.linked()
	b.clock.advance(4 * time.Hour)
	b.goOn()
	b.goOn()
	b.wantPushed(waitsFor3Hours, "Still waits on workshop, "+goesOnLater.String())
	b.linked(workshop)
	b.goOn()
	if len(b.sends()) != 1 {
		t.Fatal("the agent did not go on when its computer was back")
	}
}

func TestAWaitEndsWithTheOwner(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		act  func(b *bench, id string)
		want int
	}{
		"stopped": {func(b *bench, id string) {
			coretest.WantStatus(b.t, b.phone.Post("/agent-sessions/"+id+"/stop").Code, http.StatusAccepted)
		}, 0},
		"switched off": {func(b *bench, _ string) { b.fixture.Settings.Values.AgentsGoOn = false }, 0},
		"answered": {func(b *bench, id string) {
			coretest.WantStatus(b.t, b.phone.Post("/agent-sessions/"+id+"/messages", map[string]any{"text": "try again"}).Code, http.StatusAccepted)
			b.deliver(id, state(5, 1, stateWorking), state(6, 1, stateIdle))
		}, 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			id := b.work()
			b.deliver(id, limited(4, stateIdle, b.reset()))
			test.act(b, id)
			b.clock.advance(4 * time.Hour)
			b.goOn()
			if sent := b.sends(); len(sent) != test.want {
				t.Fatalf("the agent was asked with %+v", sent)
			}
			if ended := b.session(id); ended.Continues != "" {
				t.Fatalf("the session still waits: %+v", ended)
			}
		})
	}
}

func TestAWaitOfAYearIsNoWait(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.work()
	b.deliver(id, limited(4, stateIdle, b.clock.read().Add(365*24*time.Hour)))
	if ended := b.wantState(id, stateIdle); ended.Continues != "" {
		t.Fatalf("the session waits: %+v", ended)
	}
}

func TestAWaitIsNamedRoughly(t *testing.T) {
	t.Parallel()
	for wait, want := range map[time.Duration]string{
		-time.Hour: "1 minute", 40 * time.Second: "1 minute", 89 * time.Minute: "89 minutes", 160 * time.Minute: "3 hours", 5 * 24 * time.Hour: "5 days",
	} {
		if got := roughly(wait).String(); got != want {
			t.Errorf("%s is named %q, want %q", wait, got, want)
		}
	}
}
