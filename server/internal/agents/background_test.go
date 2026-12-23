package agents

import (
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func behind(number, count int64, detail string) nodelink.AgentEvent {
	return nodelink.AgentEvent{Number: number, Run: 1, Kind: "state", Background: &count, Detail: detail}
}

func (b *bench) wantBackground(id string, want int64) {
	b.t.Helper()
	if session := b.wantState(id, stateIdle); session.Background != want {
		b.t.Fatalf("%d tasks run in the background, want %d", session.Background, want)
	}
}

func TestWorkInTheBackgroundIsShownAndItsEndIsQuiet(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.work()
	before := len(b.events(id))
	b.deliver(id, behind(4, 2, ""), state(5, 1, stateIdle))
	b.wantBackground(id, 2)
	b.deliver(id, behind(6, 1, ""), behind(7, 0, ""))
	b.wantBackground(id, 0)
	if added := b.events(id)[before:]; len(added) != 1 {
		t.Fatalf("the timeline got %q", outline(added))
	}
	b.wantPushed("Finished on workshop")
}

func TestLostWorkInTheBackgroundIsToldOnce(t *testing.T) {
	t.Parallel()
	reason := "1 background task ended, because the node on this computer was shut down"
	for name, lose := range map[string]func(b *bench, id string){
		"by its node":        func(b *bench, id string) { b.deliver(id, behind(6, 0, reason)) },
		"in a crash":         func(b *bench, _ string) { b.comesBack() },
		"by its node, later": func(b *bench, id string) { b.comesBack(); b.deliver(id, behind(6, 0, reason)) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			id := b.work()
			b.deliver(id, behind(4, 1, ""), state(5, 1, stateIdle))
			lose(b, id)
			b.wantBackground(id, 0)
			told := slices.DeleteFunc(b.events(id), func(event AgentEvent) bool { return event.Detail != reason && event.Detail != lostBackground })
			if len(told) != 1 {
				t.Fatalf("the lost work is told %d times", len(told))
			}
			b.wantPushed("Finished on workshop", "Background work ended on workshop")
		})
	}
}
