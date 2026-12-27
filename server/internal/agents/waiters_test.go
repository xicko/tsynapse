package agents

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestALostRequestDoesNotEndTheOneThatReplacedIt(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	first := b.ask(id)
	again := b.askAgain(id, first.id)
	select {
	case err := <-first.failed:
		if !refusedWith(err, nodelink.CodeUnavailable) {
			t.Fatalf("the replaced request ended with %v", err)
		}
	case <-time.After(until.Patience()):
		t.Fatal("two calls wait for one answer")
	}
	coretest.WantStatus(t, b.decide(b.phone, first.id, "allow", ""), http.StatusOK)
	if !again.wait(t).Allowed {
		t.Fatal("the answer did not arrive")
	}
	until.True(b.t, "nobody waits", func() bool {
		b.service.waiters.mutex.Lock()
		defer b.service.waiters.mutex.Unlock()
		return len(b.service.waiters.current)+len(b.service.waiters.perNode) == 0
	})
}

func TestAnotherComputerCannotEndAWaitingRequest(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	asked := b.ask(id)
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	forged := nodelink.AgentApproval{ID: asked.id, SessionID: id, Run: 1, Tool: "Bash"}
	if err := b.link(ctx, attic, nodelink.MethodAgentApproval, forged, nil); !refusedWith(err, nodelink.CodeNotFound) {
		t.Fatalf("approval = %v", err)
	}
	coretest.WantStatus(t, b.decide(b.phone, asked.id, "allow", ""), http.StatusOK)
	if !asked.wait(t).Allowed {
		t.Fatal("the answer did not arrive")
	}
}
