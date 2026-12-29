//go:build darwin || linux

package agent

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func (b *bench) waitForGoal(id, state, text string) {
	b.t.Helper()
	until.True(b.t, "the computer tells that the goal is "+state, func() bool {
		var last nodelink.AgentGoal
		for _, event := range b.hub.received(id) {
			if event.Goal != nil {
				last = *event.Goal
			}
		}
		return last.State == state && last.Text == text
	})
}

func TestTheComputerTellsWhatBecameOfAGoal(t *testing.T) {
	t.Parallel()
	for _, provider := range []string{claudeName, codexName} {
		t.Run(provider, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			folder := b.computer.Folder("app")
			id := b.start(b.request(provider, folder, "/goal reach 3"))
			b.waitForGoal(id, nodelink.GoalReached, "reach 3")
			b.waitForNote(id, "the goal is reached: reach 3")
			b.waitForRests(id, 1)
			b.say(id, "/goal reach 100000")
			b.waitForGoal(id, nodelink.GoalActive, "reach 100000")
			b.stopTurn(id)
			if err := b.call(nodelink.MethodAgentStop, nodelink.AgentStop{SessionID: id, Run: 1}, nil); err != nil {
				t.Fatal(err)
			}
			until.True(t, "the program ends", func() bool { return b.executor.find(id) == nil })
			before := b.hub.received(id)
			next := b.request(provider, folder, "/goal clear")
			next.SessionID, next.Run, next.LastEvent = id, 2, int64(len(before))
			next.ResumeToken = b.wishToRewind(provider, folder, id, 1).Conversation
			b.start(next)
			b.waitForGoal(id, nodelink.GoalRemoved, "")
			for _, event := range b.hub.received(id)[len(before):] {
				if strings.HasPrefix(event.Text, "step ") {
					t.Errorf("a turn toward the goal began: %q", event.Text)
				}
			}
		})
	}
}

func TestAGoalWithoutProgressStopsTheAgentUntilTheNextMessage(t *testing.T) {
	t.Parallel()
	for _, provider := range []string{claudeName, codexName} {
		t.Run(provider, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			id := b.start(b.request(provider, b.computer.Folder("app"), "say ready"))
			b.waitForRests(id, 1)
			const goal, halted = "reach 100000 idly", "the agent stopped, because 8 turns in a row brought nothing new toward the goal"
			b.say(id, "/goal "+goal)
			b.waitForNote(id, halted)
			b.waitForRests(id, 2)
			b.waitForGoal(id, nodelink.GoalHalted, goal)
			before := len(b.hub.received(id))
			b.say(id, "say continue")
			until.True(t, "the agent works on until the limit again", func() bool {
				return slices.ContainsFunc(b.hub.received(id)[before:], func(event nodelink.AgentEvent) bool { return event.Detail == halted })
			})
			b.waitForRests(id, 3)
			if err := b.call(nodelink.MethodAgentStop, nodelink.AgentStop{SessionID: id, Run: 1}, nil); err != nil {
				t.Fatal(err)
			}
			until.True(t, "the program ends", func() bool { return b.executor.find(id) == nil })
			b.waitForGoal(id, nodelink.GoalHalted, goal)
		})
	}
}

func TestOnlyWhatIsNewIsProgressTowardAGoal(t *testing.T) {
	t.Parallel()
	var pace goalPace
	turn := func(steps ...string) string {
		for _, step := range steps {
			pace.meets("tool", "Bash", step)
		}
		return pace.ends()
	}
	for index := range goalTurnsWithoutNews {
		if why := turn("go test"); why != "" {
			t.Fatalf("turn %d with the same command: %s", index, why)
		}
	}
	if why := turn("go test"); why == "" {
		t.Fatal("the same command again and again counts as progress")
	}
	pace.begins()
	for index := range goalTurnsAtMost - 1 {
		if why := turn(strconv.Itoa(index)); why != "" {
			t.Fatalf("turn %d with something new: %s", index, why)
		}
	}
	if why := turn("one more"); why == "" {
		t.Fatal("a goal runs without an end")
	}
}
