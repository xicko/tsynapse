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
	if len(findings) != 1 || findings[0].Subject != "claude" || findings[0].Level != 1 || findings[0].Title.String() != "Claude Code sends messages tsynapse cannot read" {
		t.Fatalf("the hub finds %+v", findings)
	}
	if detail := findings[0].Detail; !strings.Contains(detail.String(), "workshop, version 2.1.400: other (8), system/new (5).") {
		t.Fatalf("the detail is %q", detail)
	}

	b.clock.advance(unknownShownFor + time.Hour)
	if findings := b.unknown(); len(findings) != 0 {
		t.Fatalf("a week later the hub still finds %+v", findings)
	}
}

func TestTheProblemEndsWithANodeThatKnowsTheMessages(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	learned, other := nodelink.AgentUnknownKind{Name: "system/new", Count: 2}, nodelink.AgentUnknownKind{Name: "system/other", Count: 1}
	links := func(known ...nodelink.AgentKnown) {
		t.Helper()
		report := nodelink.AgentSync{Instance: instance, Running: []nodelink.AgentRun{{SessionID: id, Run: 1}}, Known: known}
		if err := b.link(t.Context(), workshop, nodelink.MethodAgentSync, report, nil); err != nil {
			t.Fatal(err)
		}
	}
	detail := func() string {
		t.Helper()
		findings := b.unknown()
		if len(findings) == 0 {
			return ""
		}
		_, names, _ := strings.Cut(findings[0].Detail.String(), ": ")
		names, _, _ = strings.Cut(names, " Report ")
		return names
	}
	links()
	b.deliver(id, met(state(1, 1, stateWorking), "2.1.400", learned, other))
	links(nodelink.AgentKnown{Provider: "codex", Kinds: []string{learned.Name}})
	if names := detail(); names != "system/new (2), system/other (1)." {
		t.Fatalf("with an older node the hub names %q", names)
	}
	links(nodelink.AgentKnown{Provider: "claude", Kinds: []string{learned.Name}})
	if names := detail(); names != "system/other (1)." {
		t.Fatalf("with a node that knows one of them the hub names %q", names)
	}
	b.deliver(id, met(state(2, 1, stateWorking), "2.1.400", learned))
	if names := detail(); names != "system/other (1)." {
		t.Fatalf("after an event from before the update the hub names %q", names)
	}
	links(nodelink.AgentKnown{Provider: "claude", Kinds: []string{learned.Name, other.Name}})
	if names := detail(); names != "" {
		t.Fatalf("with a node that knows both the hub still names %q", names)
	}
	unread := nodelink.AgentUnknownKind{Name: "unreadable", Count: 3}
	b.deliver(id, met(state(3, 1, stateWorking), "2.1.400", unread))
	links(nodelink.AgentKnown{Provider: "claude", Kinds: []string{learned.Name}})
	if names := detail(); names != "unreadable (3)." {
		t.Fatalf("with the same version of the node the hub names %q", names)
	}
	links(nodelink.AgentKnown{Provider: "claude", Kinds: []string{learned.Name}, Settled: []string{unread.Name}})
	if names := detail(); names != "" {
		t.Fatalf("with another version of the node the hub still names %q", names)
	}
	b.deliver(id, met(state(4, 1, stateWorking), "2.1.400", unread))
	if names := detail(); names != "unreadable (3)." {
		t.Fatalf("after another message that nobody could read the hub names %q", names)
	}
}
