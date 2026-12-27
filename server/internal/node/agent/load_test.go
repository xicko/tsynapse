//go:build darwin || linux

package agent

import (
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const workMillis = 300

func (b *bench) load() nodelink.AgentLoad {
	b.t.Helper()
	var told nodelink.AgentLoad
	if err := b.call(nodelink.MethodAgentLoad, struct{}{}, &told); err != nil {
		b.t.Fatal(err)
	}
	return told
}

func TestWhatEachAgentTakesIsMeasuredWithEverythingItStarted(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	if alone := b.load(); alone.Sessions == nil || len(alone.Sessions) != 0 || alone.Processors < 1 || alone.Memory <= alone.MemoryInUse || alone.OverMillis < 500 {
		t.Fatalf("without an agent the computer tells %+v", alone)
	}
	calm := b.start(b.request(claudeName, b.computer.Folder("calm"), "say done"))
	b.waitForState(calm, stateIdle)
	folder := b.computer.Folder("busy")
	busy := b.start(b.request(codexName, folder, "children\nrun while :; do :; done"))
	agenttest.Children(t, folder)
	var last []nodelink.AgentSessionLoad
	taken := map[string]float64{}
	until.True(t, "the busy agent takes the processor", func() bool {
		told := b.load()
		if slices.Equal(told.Sessions, last) {
			return false
		}
		last = told.Sessions
		shares := map[string]nodelink.AgentSessionLoad{}
		for _, session := range told.Sessions {
			shares[session.SessionID] = session
			taken[session.SessionID] += session.Processor / 100 * float64(told.Processors) * float64(told.OverMillis)
		}
		working, resting := shares[busy], shares[calm]
		return len(shares) == 2 && working.Processes >= 5 && resting.Processes == 1 && resting.Memory > 0 &&
			taken[busy] > workMillis && taken[busy] > 2*taken[calm]
	})
	if err := b.call(nodelink.MethodAgentStop, nodelink.AgentStop{SessionID: busy, Run: 1}, nil); err != nil {
		t.Fatal(err)
	}
	until.True(t, "the agent that ended is gone", func() bool { return len(b.load().Sessions) == 1 })
}
