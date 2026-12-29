//go:build darwin || linux

package agent

import (
	"slices"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func (b *bench) goalNotes(id string) []string {
	var notes []string
	for _, event := range b.hub.received(id) {
		if event.Kind == "state" && strings.Contains(event.Detail, "goal") {
			notes = append(notes, event.Detail)
		}
	}
	return notes
}

func (b *bench) waitForNote(id, note string) {
	b.t.Helper()
	b.waitFor(id, note, func(event nodelink.AgentEvent) bool { return event.Detail == note })
}

func TestCodexWorksUntilTheGoalIsReached(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	request := b.request(codexName, b.computer.Folder("app"), "say ready")
	request.ApprovalPolicy = policyEdit
	id := b.start(request)
	b.waitForRests(id, 1)
	if err := b.adjust(id, choices{policy: policyReadOnly}); err != nil {
		t.Fatal(err)
	}
	b.say(id, "/goal reach 4")
	b.waitForNote(id, "the goal is reached: reach 4")
	b.waitForRests(id, 2)
	steps, rests := 0, 0
	for _, event := range b.hub.received(id) {
		switch {
		case strings.HasPrefix(event.Text, "step "):
			steps++
			if !strings.HasSuffix(event.Text, "never read-only") {
				t.Errorf("a turn of the goal works with other settings: %q", event.Text)
			}
		case event.State == stateIdle:
			rests++
		}
	}
	if want := []string{"the goal is set: reach 4", "the goal is reached: reach 4"}; steps != 4 || rests != 2 || !slices.Equal(b.goalNotes(id), want) {
		t.Fatalf("%d steps, %d rests, notes %q", steps, rests, b.goalNotes(id))
	}
}

func TestTheCommandsOfAGoal(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	id := b.start(b.request(codexName, b.computer.Folder("app"), "/goal"))
	b.waitForRests(id, 1)
	b.say(id, "/goal reach 100000")
	b.waitForNote(id, "the goal is set: reach 100000")
	b.say(id, "/goal pause")
	b.waitForRests(id, 2)
	b.say(id, "/goal")
	b.waitForRests(id, 3)
	b.say(id, "/goal resume")
	b.waitForNote(id, "the agent continues with the goal: reach 100000")
	b.say(id, "/goal Clear")
	b.waitForRests(id, 4)
	b.say(id, "/goal clear")
	b.waitForRests(id, 5)
	want := []string{
		noGoalDetail, "the goal is set: reach 100000", "the goal is paused: reach 100000", "the goal is paused: reach 100000",
		"the agent continues with the goal: reach 100000", "the goal is removed: reach 100000", noGoalDetail,
	}
	if notes := b.goalNotes(id); !slices.Equal(notes, want) {
		t.Fatalf("notes %q, want %q", notes, want)
	}
	b.say(id, "/goal "+strings.Repeat("a", goalLongest+1))
	b.waitForRests(id, 6)
	b.say(id, "stiff")
	b.waitForRests(id, 7)
	b.say(id, "/goal reach 2")
	b.waitForRests(id, 8)
	for _, problem := range []string{"error a goal has at most 4000 characters", "error codex did not take the goal. goals are turned off"} {
		if got := outline(b.hub.received(id)); !slices.Contains(got, problem) {
			t.Errorf("%q is missing in %q", problem, got)
		}
	}
}

func TestAStopHoldsAlthoughTheGoalStands(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	id := b.start(b.request(codexName, b.computer.Folder("app"), "/goal reach 100000"))
	b.waitForNote(id, "the goal is set: reach 100000")
	if err := b.call(nodelink.MethodAgentInterrupt, nodelink.AgentInterrupt{SessionID: id, Run: 1}, nil); err != nil {
		t.Fatal(err)
	}
	b.waitFor(id, "the turn is stopped", func(event nodelink.AgentEvent) bool { return event.State == stateIdle && event.Interrupted })
	b.say(id, "/goal clear")
	b.waitForRests(id, 2)
}

func TestAGoalKeepsTheSessionAtWorkBetweenItsTurns(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		report := &notedReport{}
		talk, matches := codex{}.converse(run{report: report, live: report, policy: policyEdit}, func(any) error { return nil }).(*codexConversation)
		if !matches {
			t.Fatal("codex has another conversation")
		}
		defer talk.leave()
		talk.threadID = "thr"
		tell := func(method, params string) {
			talk.receive([]byte(`{"method":"` + method + `","params":{"threadId":"thr",` + params + `}}`))
		}
		tell("thread/goal/updated", `"turnId":null,"goal":{"objective":"ship it","status":"active"}`)
		for _, turn := range []string{"one", "two"} {
			tell("turn/started", `"turn":{"id":"`+turn+`"}`)
			tell("turn/completed", `"turn":{"id":"`+turn+`","status":"completed"}`)
		}
		if err := talk.adjust(t.Context(), choices{policy: policyReadOnly}); err == nil {
			t.Error("a stricter setting was taken, although the next turn begins with the old one")
		}
		wantNoted(t, report, "working", "working")
		until.StillAfter(goalGap * slowness)
		wantNoted(t, report, "idle")
		tell("turn/started", `"turn":{"id":"three"}`)
		tell("thread/goal/updated", `"turnId":"three","goal":{"objective":"ship it","status":"blocked"}`)
		tell("turn/completed", `"turn":{"id":"three","status":"completed"}`)
		wantNoted(t, report, "working", "tells the agent needs your help to reach the goal: ship it", "idle")
	})
}
