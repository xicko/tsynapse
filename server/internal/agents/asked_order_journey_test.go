//go:build darwin || linux

package agents_test

import (
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
)

func TestWhatAnAgentWroteStandsBeforeWhatItAsks(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	computer := agenttest.Install(t)
	s.startNode("workshop", computer)
	for round := range 5 {
		id := s.start("say Hello\nuse Bash {\"command\":\"make\"}", target("workshop", "codex", computer.Folder("app")))[0].ID
		s.waitForState(id, "waiting")
		s.hears(id, "Hello")
		var told []string
		for _, event := range s.timeline(id) {
			told = append(told, event.Kind)
		}
		if want := []string{"prompt", "state", "message", "tool", "state"}; !slices.Equal(told, want) {
			t.Errorf("round %d: the timeline tells %q, want %q", round, told, want)
		}
	}
}
