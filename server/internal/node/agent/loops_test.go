//go:build darwin || linux

package agent

import (
	"fmt"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func timer(id string, isRecurring bool, next time.Duration) string {
	return fmt.Sprintf(`timer {"id":%q,"schedule":"5 * * * *","recurring":%t,"loop":%t,"prompt":"say again","next_fire_at":%d}`, id, isRecurring, !isRecurring, time.Now().Add(next).UnixMilli())
}

func tellsLoops(ids ...string) func(nodelink.AgentEvent) bool {
	return func(event nodelink.AgentEvent) bool {
		if event.Loops == nil || len(event.Loops.Items) != len(ids) {
			return false
		}
		for index, loop := range event.Loops.Items {
			if loop.ID != ids[index] {
				return false
			}
		}
		return true
	}
}

func TestAnAgentStaysWhileItsLoopComesBackSoon(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		next  time.Duration
		stays bool
	}{"within the hour": {50 * time.Minute, true}, "in a few hours": {5 * time.Hour, false}, "never came": {-time.Hour, false}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			id := b.start(b.request(claudeName, b.computer.Folder("app"), timer("a", true, test.next)+"\nsay set"))
			b.waitFor(id, "the loop is told", tellsLoops("a"))
			b.waitForState(id, stateIdle)
			running := b.executor.find(id)
			running.closeIdle()
			if stays := running.context.Err() == nil; stays != test.stays {
				t.Fatalf("the process stays: %t, want %t", stays, test.stays)
			}
		})
	}
}

func TestARoundThatBeginsMovesItsLoop(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	id := b.start(b.request(claudeName, b.computer.Folder("app"), timer("hourly", true, 30*time.Second)+"\n"+timer("own", false, time.Minute)+"\nsay set"))
	b.waitFor(id, "the loops are told", tellsLoops("hourly", "own"))
	b.waitForState(id, stateIdle)
	running := b.executor.find(id)
	running.beginsRound(time.Now())
	b.waitFor(id, "the next round is an hour later", func(event nodelink.AgentEvent) bool {
		return tellsLoops("hourly", "own")(event) && time.Until(event.Loops.Items[0].NextAt) > 50*time.Minute
	})
	running.beginsRound(time.Now())
	b.waitFor(id, "a round that sets its own time is gone until it sets the next", tellsLoops("hourly"))
	running.beginsRound(time.Now())
	if left := latest(b.hub.received(id)); left.Loops == nil || len(left.Loops.Items) != 1 {
		t.Fatalf("a round that is not due changed the loops: %+v", left)
	}
}
