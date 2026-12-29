package agents

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

func (b *bench) atWork() []AgentAtWork {
	b.t.Helper()
	response := b.phone.Get("/agents-at-work")
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	if strings.Contains(response.Body.String(), "secret") || strings.Contains(response.Body.String(), "private") {
		b.t.Fatalf("a widget gets what was said: %s", response.Body)
	}
	return coretest.Decode[AgentAtWorkList](b.t, response.Body.Bytes()).Items
}

func (b *bench) wantSince(at AgentAtWork, want time.Time) {
	b.t.Helper()
	if !at.Since.Equal(want) {
		b.t.Fatalf("%q is at work since %s, want %s", at.Title, at.Since, want)
	}
}

func TestAWidgetHearsWhoWaitsAndSinceWhen(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.linked(workshop)
	if items := b.atWork(); len(items) != 0 {
		t.Fatalf("at work without a session: %v", items)
	}
	first := b.startOne()
	firstBegan := b.clock.read()
	b.deliver(first.ID, state(1, 1, stateWorking), used(2, "Read"))
	b.clock.advance(time.Minute)
	other := b.startOne()
	otherBegan := b.clock.read()
	b.deliver(other.ID, state(1, 1, stateWorking))
	b.clock.advance(time.Minute)
	b.deliver(first.ID, used(3, "Bash"))

	items := b.atWork()
	if len(items) != 2 || items[0].SessionID != first.ID || items[0].Computer != "workshop" || items[0].Request != nil {
		t.Fatalf("at work are %+v", items)
	}
	b.wantSince(items[0], firstBegan)
	b.wantSince(items[1], otherBegan)

	asked := b.ask(other.ID)
	items = b.atWork()
	if request := items[0].Request; items[0].SessionID != other.ID || request == nil || request.ID != asked.id || request.Kind != kindPermission || request.Tool != "Bash" {
		t.Fatalf("the one that waits is not first: %+v", items)
	}
	b.wantSince(items[0], b.clock.read())
	b.decide(b.phone, asked.id, "allow", "")
	asked.wait(t)

	b.deliver(other.ID, state(2, 1, stateIdle))
	b.deliver(first.ID, state(4, 1, stateIdle))
	b.clock.advance(time.Hour)
	b.deliver(first.ID, state(5, 1, stateWorking))
	items = b.atWork()
	if len(items) != 1 || items[0].SessionID != first.ID {
		t.Fatalf("at work are %+v", items)
	}
	b.wantSince(items[0], b.clock.read())
}
