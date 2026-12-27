package agents

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestAComputerCannotFillTheHubWithWaitingRequests(t *testing.T) {
	t.Parallel()
	held := newWaiters()
	kept := make([]*waiter, 0, waitingLimit)
	for range waitingLimit {
		joined, err := held.join(waiting{nodeID: workshop, approvalID: uuid.New()})
		if err != nil {
			t.Fatal(err)
		}
		kept = append(kept, joined)
	}
	if _, err := held.join(waiting{nodeID: workshop, approvalID: uuid.New()}); !refusedWith(err, nodelink.CodeUnavailable) {
		t.Fatalf("request %d: %v", waitingLimit+1, err)
	}
	if _, err := held.join(waiting{nodeID: attic, approvalID: uuid.New()}); err != nil {
		t.Fatalf("another computer cannot ask: %v", err)
	}
	if _, err := held.join(kept[0].request); err != nil {
		t.Fatalf("asking again was refused: %v", err)
	}
	held.leave(kept[0])
	if _, err := held.join(waiting{nodeID: workshop, approvalID: uuid.New()}); err == nil {
		t.Fatal("a replaced request made room for another one")
	}
	held.leave(kept[1])
	if _, err := held.join(waiting{nodeID: workshop, approvalID: uuid.New()}); err != nil {
		t.Fatalf("an ended request made no room: %v", err)
	}
}

func TestAnOversizedRequestIsRefused(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	padded := map[string]any{
		"id": uuid.NewString(), "sessionId": b.startOne().ID, "run": 1, "tool": "Bash", "summary": "ls",
		"padding": strings.Repeat("a", askingBodyLimit),
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	if err := b.link(ctx, workshop, nodelink.MethodAgentApproval, padded, nil); !refusedWith(err, nodelink.CodeInvalid) {
		t.Fatalf("approval = %v", err)
	}
	if len(b.approvals("")) != 0 {
		t.Fatal("the request was stored")
	}
}

func TestStoredEventsHaveALimit(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	prompt := strings.Repeat("界", 100_000)
	huge := strings.Repeat("é", 1<<20)
	b.deliver(id,
		nodelink.AgentEvent{Number: 1, Run: 1, Kind: "prompt", Text: prompt},
		nodelink.AgentEvent{Number: 2, Run: 1, Kind: "result", Tool: huge, Text: huge, Detail: huge},
	)
	events := b.events(id)
	if events[0].Text != prompt {
		t.Fatal("a prompt of the allowed length was cut")
	}
	last := events[1]
	if len(last.Text) > eventTextLimit+100 || len(last.Detail) > eventToolDetail+100 || len(last.Tool) > toolLimit*4 {
		t.Fatalf("stored %d, %d and %d bytes", len(last.Text), len(last.Detail), len(last.Tool))
	}
	if !strings.HasSuffix(last.Text, " more characters") {
		t.Fatalf("the cut is not visible: %q", last.Text[len(last.Text)-40:])
	}
}

func TestOneBatchCausesOnePush(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	var batch []nodelink.AgentEvent
	for number := int64(1); number <= 100; number += 2 {
		batch = append(batch, state(number, 1, stateWorking), state(number+1, 1, stateIdle))
	}
	b.deliver(id, batch...)
	if got := b.pushed(); !slices.Equal(got, []string{"Finished on workshop"}) {
		t.Fatalf("pushed %q", got)
	}
	b.deliver(id, state(101, 1, stateWorking), state(102, 1, stateIdle), state(103, 1, stateWorking))
	if got := b.pushed(); len(got) != 1 {
		t.Fatalf("an agent that works again was reported as finished: %q", got)
	}
}

func TestAComputerCannotFloodThePushQueue(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	number := int64(0)
	turn := func() {
		b.deliver(id, nodelink.AgentEvent{Number: number + 1, Run: 1, Kind: kindPrompt, Text: "go on"}, state(number+2, 1, stateWorking))
		b.deliver(id, state(number+3, 1, stateIdle))
		number += 3
	}
	for range pushBurst + 20 {
		turn()
	}
	if got := len(b.pushed()); got != pushBurst {
		t.Fatalf("%d push messages were sent, want %d", got, pushBurst)
	}
	b.ask(id)
	if got := b.pushed(); len(got) != pushBurst+1 || got[pushBurst] != "workshop waits for your answer: Bash" {
		t.Fatal("finished turns used up the push messages for requests")
	}
	b.clock.advance(2 * pushInterval)
	for range 5 {
		turn()
	}
	if got := len(b.pushed()); got != pushBurst+3 {
		t.Fatalf("%d push messages after a pause, want %d", got, pushBurst+3)
	}
}

func TestTheAllowanceNeverGrowsBeyondItsLimit(t *testing.T) {
	t.Parallel()
	pushes := newAllowances()
	source := pushSource{nodeID: workshop}
	now := time.Now()
	pushes.take(source, now)
	now = now.Add(time.Hour)
	taken, reported := 0, 0
	for range pushBurst * 2 {
		allowed, firstRefusal := pushes.take(source, now)
		if allowed {
			taken++
		}
		if firstRefusal {
			reported++
		}
	}
	if taken != pushBurst || reported != 1 {
		t.Fatalf("%d messages were allowed and %d refusals reported", taken, reported)
	}
}
