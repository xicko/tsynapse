//go:build darwin || linux

package agent

import (
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestAToolNameIsNeverTooLongForTheLink(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	long := strings.Repeat("a", nameLimit) + "b"
	name := "mcp__" + long
	id := b.start(b.request(claudeName, b.computer.Folder("app"), "use "+name+" {}"))
	events := b.waitForState(id, stateIdle)
	if len(b.hub.requests()) != 0 {
		t.Fatal("a request without a readable name reached the hub")
	}
	refused := slices.ContainsFunc(events, func(event nodelink.AgentEvent) bool { return event.Kind == "result" && event.Detail == "failed" })
	if !refused {
		t.Fatalf("the tool was not refused: %q", outline(events))
	}
	for _, event := range events {
		if len(event.Tool) > nameLimit {
			t.Fatalf("an event names a tool with %d bytes", len(event.Tool))
		}
	}
}
