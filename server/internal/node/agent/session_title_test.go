//go:build darwin || linux

package agent

import (
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) titlesOf(id string) []string {
	var told []string
	for _, event := range b.hub.received(id) {
		if event.SuggestedTitle != "" {
			told = append(told, event.State+event.SuggestedTitle)
		}
	}
	return told
}

func TestAnAgentNamesItsSessionOnceWhenAsked(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	request := b.request(claudeName, b.computer.Folder("named"), "say hello")
	request.Titles = true
	id := b.start(request)
	b.waitFor(id, "the first answer", func(event nodelink.AgentEvent) bool { return event.State == stateIdle })
	b.say(id, "title Repair of the pump\nsay done")
	b.waitFor(id, "the name", func(event nodelink.AgentEvent) bool { return event.SuggestedTitle != "" })
	b.say(id, "title Something else\nsay last")
	b.waitFor(id, "the last answer", func(event nodelink.AgentEvent) bool { return event.Text == "last" })
	if told := b.titlesOf(id); !slices.Equal(told, []string{"Repair of the pump"}) {
		t.Fatalf("named %q", told)
	}
}

func TestAnAgentKeepsItsNameToItselfUnasked(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	id := b.start(b.request(claudeName, b.computer.Folder("unnamed"), "title Repair of the pump\nsay done"))
	b.waitFor(id, "the answer", func(event nodelink.AgentEvent) bool { return event.State == stateIdle })
	if told := b.titlesOf(id); len(told) != 0 {
		t.Fatalf("named %q", told)
	}
}
