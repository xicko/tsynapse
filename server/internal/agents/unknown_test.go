package agents

import (
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) unknown() []core.Finding {
	b.t.Helper()
	findings, err := b.service.Checks()[0].Look(b.t.Context())
	if err != nil {
		b.t.Fatal(err)
	}
	return findings
}

func met(event nodelink.AgentEvent, version string, kinds ...nodelink.AgentUnknownKind) nodelink.AgentEvent {
	event.Unknown = &nodelink.AgentUnknown{Version: version, Kinds: kinds}
	return event
}

func TestUnknownMessagesAreAProblemWithTheVersion(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	if findings := b.unknown(); len(findings) != 0 {
		t.Fatalf("without an unknown message the hub finds %+v", findings)
	}
	b.deliver(id, met(state(1, 1, stateWorking), "", nodelink.AgentUnknownKind{Name: "system/new", Count: 1}))
	idle := met(state(2, 1, stateIdle), "2.1.400", nodelink.AgentUnknownKind{Name: "system/new", Count: 4}, nodelink.AgentUnknownKind{Name: "other", Count: 7},
		nodelink.AgentUnknownKind{Name: "words with\nspaces", Count: 1}, nodelink.AgentUnknownKind{Name: "nothing", Count: 0})
	b.deliver(id, idle)
	b.deliver(id, idle)
	b.deliver(id, state(3, 1, stateStopped), met(state(4, 1, ""), "", nodelink.AgentUnknownKind{Name: "other", Count: 1}))
	findings := b.unknown()
	if len(findings) != 1 || findings[0].Subject != "claude" || findings[0].Level != 1 || findings[0].Title != "Claude Code sends messages that tsynapse does not know" {
		t.Fatalf("the hub finds %+v", findings)
	}
	if detail := findings[0].Detail; !strings.HasSuffix(detail, "workshop, version 2.1.400: other (8), system/new (5).") {
		t.Fatalf("the detail is %q", detail)
	}

	b.clock.advance(unknownShownFor + time.Hour)
	if findings := b.unknown(); len(findings) != 0 {
		t.Fatalf("a week later the hub still finds %+v", findings)
	}
}
