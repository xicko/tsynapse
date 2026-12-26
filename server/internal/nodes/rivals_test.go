package nodes

import (
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestTwoNodesOfOneComputerAreAProblem(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	for range rivalTakeovers {
		h.link(laptop, nodelink.CapabilityWake)
	}
	if problem := h.node(laptop).Problem; problem != "" {
		t.Fatalf("a computer that came back twice has the problem %q", problem)
	}
	h.link(laptop, nodelink.CapabilityWake)
	h.link(server, nodelink.CapabilityWake)
	if problem := h.node(laptop).Problem; problem != rivalsProblem {
		t.Fatalf("problem = %q", problem)
	}
	if problem := h.node(server).Problem; problem != "" {
		t.Fatalf("another computer has the problem %q", problem)
	}
}

func TestAProblemWithTwoNodesIsForgotten(t *testing.T) {
	t.Parallel()
	r, start := newRivals(), time.Now()
	for takeover := range 2 * rivalTakeovers {
		if starts := r.add("laptop", start.Add(time.Duration(takeover)*time.Minute)); starts != (takeover == rivalTakeovers-1) {
			t.Fatalf("takeover %d starts a fight: %t", takeover, starts)
		}
	}
	last := start.Add((2*rivalTakeovers - 1) * time.Minute)
	if !r.fight("laptop", last) || r.fight("laptop", last.Add(rivalWindow+time.Second)) || len(r.takeovers) != 0 {
		t.Fatalf("takeovers = %v", r.takeovers)
	}
}

func TestANodeThatLeftIsNotARival(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	for range 2 * rivalTakeovers {
		h.link(laptop, nodelink.CapabilityWake).unlink()
		until.True(h.t, "the hub forgets the link", func() bool { return len(h.registry.NodeIDs()) == 0 })
	}
	if problem := h.node(laptop).Problem; problem != "" {
		t.Fatalf("a node that links again and again has the problem %q", problem)
	}
}
