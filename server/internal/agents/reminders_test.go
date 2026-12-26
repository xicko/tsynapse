package agents

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	firstBody    = "workshop waits for your answer: Bash"
	reminderBody = "workshop still waits for your answer: Bash"
)

func (b *bench) sweep(after time.Duration) {
	b.t.Helper()
	b.clock.advance(after)
	if err := b.service.expireOverdue(b.t.Context()); err != nil {
		b.t.Fatal(err)
	}
	if err := b.service.remindOfWaiting(b.t.Context()); err != nil {
		b.t.Fatal(err)
	}
}

func (b *bench) wantPushed(want ...string) {
	b.t.Helper()
	if got := b.pushed(); !slices.Equal(got, want) {
		b.t.Fatalf("pushed %q, want %q", got, want)
	}
}

func TestAnUnansweredRequestIsRememberedTwice(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	asked := b.ask(b.startOne().ID)
	b.sweep(firstReminder - time.Second)
	b.wantPushed(firstBody)
	b.sweep(time.Second)
	b.sweep(sweepInterval)
	b.wantPushed(firstBody, reminderBody)
	b.sweep(secondReminder - firstReminder)
	b.sweep(sweepInterval)
	b.sweep(5 * time.Hour)
	b.wantPushed(firstBody, reminderBody, reminderBody)

	sent := b.fixture.Push.Sent()
	for _, message := range sent {
		if message.Key != "approval:"+asked.id || !message.Urgent || !message.EndsAt.Equal(b.approval(asked.id).ExpiresAt) {
			t.Fatalf("the reminder does not replace the request: %+v", message)
		}
	}
	coretest.WantStatus(t, b.decide(b.phone, asked.id, "allow", ""), http.StatusOK)
	b.sweep(time.Hour)
	b.wantPushed(firstBody, reminderBody, reminderBody)
}

func TestARestartedHubRemindsOnlyOnce(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	asked := b.ask(id)
	b.sweep(firstReminder)
	asked.cancel()
	asked.waitForLoss(t)
	b.serve()
	b.sweep(2 * time.Hour)
	b.wantPushed(firstBody, reminderBody)
	b.askAgain(id, asked.id)
	until.True(b.t, "the computer asks again", func() bool {
		b.sweep(sweepInterval)
		return len(b.pushed()) == 3
	})
	b.sweep(sweepInterval)
	b.wantPushed(firstBody, reminderBody, reminderBody)
}

func TestNothingIsRememberedShortlyBeforeTheEnd(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.fixture.Settings.Values.AgentAnswer = firstReminder + noReminderBefore/2
	asked := b.ask(b.startOne().ID)
	b.sweep(firstReminder)
	b.wantPushed(firstBody)
	b.sweep(noReminderBefore)
	if !asked.wait(t).Expired {
		t.Fatal("the request did not expire")
	}
	b.wantPushed(firstBody)
}

func TestTheOwnerChoosesHowLongAnAgentWaits(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		setting  time.Duration
		patience int64
		want     time.Duration
	}{
		"nothing chosen":               {0, nodelink.LongestAnswer.Milliseconds(), defaultAnswerWindow},
		"chosen":                       {2 * time.Hour, 8 * 60 * 60, 2 * time.Hour},
		"the node waits shorter":       {8 * time.Hour, 60 * 60, time.Hour},
		"a node from before":           {8 * time.Hour, 0, olderAnswerWindow},
		"a node with a strange number": {8 * time.Hour, -4, olderAnswerWindow},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			b.fixture.Settings.Values.AgentAnswer = test.setting
			b.patience = test.patience
			asked := b.approval(b.ask(b.startOne().ID).id)
			if got := asked.ExpiresAt.Sub(asked.CreatedAt); got != test.want {
				t.Fatalf("the request can be answered for %s, want %s", got, test.want)
			}
			told := time.Duration(b.node.started[0].AnswerSeconds) * time.Second
			if want := b.service.answerWindow(t.Context()); told != want {
				t.Fatalf("the node was told to wait %s, want %s", told, want)
			}
			b.fixture.Settings.Values.AgentAnswer = 24 * time.Hour
			if later := b.approval(asked.ID); !later.ExpiresAt.Equal(asked.ExpiresAt) {
				t.Fatalf("a new setting moved the end of a request to %s", later.ExpiresAt)
			}
		})
	}
}

func TestAnAgentThatNobodyAnsweredSaysSo(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	b.deliver(id, state(1, 1, stateWorking))
	asked := b.ask(id)
	b.sweep(defaultAnswerWindow)
	if decision := asked.wait(t); !decision.Expired || decision.Allowed {
		t.Fatalf("the agent received %+v", decision)
	}
	stopped := state(2, 1, stateIdle)
	stopped.Tool, stopped.Detail = "Bash\n", "private words of a node"
	b.deliver(id, stopped)
	if session := b.wantState(id, stateIdle); session.Unanswered != "Bash" {
		t.Fatalf("the session says that nobody answered %q", session.Unanswered)
	}
	b.wantPushed(firstBody, "Stopped on workshop, because nobody answered: Bash")
	timeline := b.events(id)
	if last := timeline[len(timeline)-1]; last.Tool != "Bash" || last.Detail != stoppedUnanswered {
		t.Fatalf("the last event is %+v", last)
	}
	coretest.WantStatus(t, b.decide(b.phone, asked.id, "allow", ""), http.StatusConflict)

	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/messages", map[string]any{"text": "ask me again"}).Code, http.StatusAccepted)
	b.deliver(id, state(3, 1, stateWorking))
	if session := b.wantState(id, stateWorking); session.Unanswered != "" {
		t.Fatalf("a working session still says that nobody answered %q", session.Unanswered)
	}
	b.deliver(id, state(4, 1, stateIdle))
	if session := b.wantState(id, stateIdle); session.Unanswered != "" {
		t.Fatal("a finished turn counts as unanswered")
	}
}

func TestAnUnansweredSessionCanBeContinuedOrStopped(t *testing.T) {
	t.Parallel()
	unanswered := state(2, 1, stateIdle)
	unanswered.Tool = strings.Repeat("a", toolLimit*2)
	for name, test := range map[string]struct {
		startErr func(string) error
		status   int
		kept     bool
	}{
		"continued":     {nil, http.StatusAccepted, false},
		"not continued": {func(string) error { return nodelink.ErrDisconnected }, http.StatusServiceUnavailable, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			id := b.startOne().ID
			b.deliver(id, state(1, 1, stateWorking), unanswered)
			before := b.session(id).Unanswered
			if before == "" || len(before) > toolLimit+len("…") {
				t.Fatalf("the name of the tool is %q", before)
			}
			b.node.sendErr = nodelink.Errorf(nodelink.CodeNotFound, "the agent is not running")
			b.node.startErr = test.startErr
			coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/messages", map[string]any{"text": "ask me again"}).Code, test.status)
			if got := b.session(id).Unanswered; (got == before) != test.kept {
				t.Fatalf("the session says that nobody answered %q", got)
			}
			coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/stop").Code, http.StatusAccepted)
			if got := b.session(id).Unanswered; got != "" {
				t.Fatalf("a stopped session says that nobody answered %q", got)
			}
		})
	}
}
