package agents

import (
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestShortStepsLeaveOutLongOutputUntilItIsAskedFor(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	long := strings.Repeat("ө", 5_000)
	b.deliver(id,
		nodelink.AgentEvent{Number: 1, Run: 1, Kind: "tool", Tool: "Bash", Detail: "command: ls", Call: "t1"},
		nodelink.AgentEvent{Number: 2, Run: 1, Kind: "result", Tool: "Bash", Text: long, Call: "t1"},
		said(3, long),
	)
	read := func(query string) []AgentEvent {
		return coretest.Decode[AgentEventList](t, b.phone.Get("/agent-sessions/"+id+"/events"+query).Body.Bytes()).Items
	}
	short := read("?steps=short")
	if len(short) != 3 || short[0].Detail != "command: ls" || short[0].Shortened {
		t.Fatalf("a short step changed: %+v", short)
	}
	if short[1].Text != strings.Repeat("ө", shortStep) || !short[1].Shortened {
		t.Fatalf("the output has %d bytes, shortened = %v", len(short[1].Text), short[1].Shortened)
	}
	if short[2].Text != long || short[2].Shortened {
		t.Fatalf("a message lost its text")
	}
	whole := read("?after=1&limit=1")
	if len(whole) != 1 || whole[0].Text != long || whole[0].Shortened {
		t.Fatalf("the whole output did not come: %d events", len(whole))
	}
}
