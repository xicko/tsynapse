//go:build darwin || linux

package agent

import (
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
