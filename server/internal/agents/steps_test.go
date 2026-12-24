package agents

import (
	"reflect"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) stored(events ...nodelink.AgentEvent) []AgentEvent {
	b.t.Helper()
	id := b.startOne().ID
	for index := range events {
		events[index].Number, events[index].Run = int64(index)+1, 1
	}
	if last := b.deliver(id, events...); last != int64(len(events)) {
		b.t.Fatalf("the hub took %d of %d events", last, len(events))
	}
	stored := b.events(id)
	if len(stored) != len(events) {
		b.t.Fatalf("the hub has %d events, want %d", len(stored), len(events))
	}
	return stored
}

func TestAStepKeepsWhatTheComputerSaysAboutIt(t *testing.T) {
	t.Parallel()
	change := nodelink.AgentChange{Kind: "move", Path: "b.go", From: "a.go", Added: 3, Removed: 1, Diff: "@@ -1,1 +1,3 @@\n-a\n+\u202eb", Omitted: 2}
	stored := newBench(t).stored(
		nodelink.AgentEvent{Kind: "tool", Tool: "Edit", Detail: "file_path: b.go", Call: "t1", Action: "edit", About: "b.go\u202e"},
		nodelink.AgentEvent{Kind: "result", Tool: "Edit", Text: "updated", Call: "t1", Action: "edit", About: "b.go", Changes: []nodelink.AgentChange{change}},
	)
	started, ended := stored[0], stored[1]
	if started.Call != "t1" || started.Action != "edit" || started.About != "b.go\u202e" || started.Detail != "file_path: b.go" || started.Changes != nil {
		t.Errorf("the tool is %+v", started)
	}
	if ended.Call != "t1" || ended.Text != "updated" || !reflect.DeepEqual(ended.Changes, []AgentChange{AgentChange(change)}) {
		t.Errorf("the result is %+v", ended)
	}
}

func TestAnOlderComputerSendsPlainSteps(t *testing.T) {
	t.Parallel()
	for _, event := range newBench(t).stored(
		nodelink.AgentEvent{Kind: "tool", Tool: "Bash", Detail: "command: ls"},
		nodelink.AgentEvent{Kind: "result", Tool: "Bash", Text: "a.go"},
	) {
		if event.Call != "" || event.Action != "" || event.About != "" || event.Changes != nil || event.Tool != "Bash" {
			t.Errorf("the event is %+v", event)
		}
	}
}

func TestStrangeStepsAreBounded(t *testing.T) {
	t.Parallel()
	many := make([]nodelink.AgentChange, mostChanges+1)
	for index := range many {
		many[index] = nodelink.AgentChange{Kind: "burn", Path: strings.Repeat("p", pathLimit+5), Added: -4, Removed: -1, Diff: strings.Repeat("+x\n", 4000)}
	}
	many[1].Diff = strings.Repeat("+", diffLimit+1)
	stored := newBench(t).stored(
		nodelink.AgentEvent{Kind: "result", Call: strings.Repeat("c", callLimit+1), Action: "dance", About: "one\ntwo" + strings.Repeat("x", 5000), Changes: many},
		nodelink.AgentEvent{Kind: "message", Text: "hello", Call: "t1", Action: "run", About: "rm", Changes: many[:1]},
	)
	result, message := stored[0], stored[1]
	if result.Call != "" || result.Action != otherAction || result.About != "one" || len(result.Changes) != mostChanges {
		t.Errorf("the result has the call %q, the action %q, the line %q and %d changes", result.Call, result.Action, result.About, len(result.Changes))
	}
	total := 0
	for _, change := range result.Changes {
		total += len(change.Diff)
		if change.Kind != otherChange || change.Added != 0 || change.Removed != 0 || len(change.Path) > pathLimit+len("…") || (change.Diff == "") != (change.Omitted > 0) {
			t.Fatalf("a change is %+v", change)
		}
	}
	if total == 0 || total > diffsLimit {
		t.Errorf("the diffs have %d bytes", total)
	}
	if message.Call != "" || message.Action != "" || message.About != "" || message.Changes != nil {
		t.Errorf("a message pretends to be a step: %+v", message)
	}
}
