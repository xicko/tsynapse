//go:build darwin || linux

package agent

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func TestClaudeGoesOnAfterAHelperWithoutAMessage(t *testing.T) {
	t.Parallel()
	recorded, err := os.ReadFile("testdata/claude-goes-on-after-a-helper.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	report, talk, sent := converseWithClaude(t)
	if err := talk.send(prompt{text: "begin"}); err != nil {
		t.Fatal(err)
	}
	for line := range strings.Lines(strings.ReplaceAll(string(recorded), "prompt_1", sent())) {
		talk.receive([]byte(line))
	}
	noted := slices.Compact(slices.DeleteFunc(report.noted, func(line string) bool {
		return line != "working" && line != "idle" && !strings.HasPrefix(line, "message ") && !strings.HasPrefix(line, "tool Bash command: echo")
	}))
	want := []string{"working", "message started.", "idle", "working", "tool Bash command: echo second\ndescription: Print the word second", "message done", "idle"}
	if !slices.Equal(noted, want) {
		t.Fatalf("noted %q, want %q", noted, want)
	}
}

func TestALateWordOfTheLastTurnDoesNotEndTheNextOne(t *testing.T) {
	t.Parallel()
	report, talk, _ := converseWithClaude(t)
	if err := talk.send(prompt{text: "one"}); err != nil {
		t.Fatal(err)
	}
	talk.receive([]byte(`{"type":"result","subtype":"success","result":"first"}`))
	wantNoted(t, report, "working", "message first", "idle")
	isTold := make(chan struct{})
	taken := func() error {
		go func() {
			defer close(isTold)
			talk.receive([]byte(`{"type":"system","subtype":"session_state_changed","state":"idle"}`))
		}()
		return nil
	}
	if err := talk.send(prompt{text: "two", taken: taken}); err != nil {
		t.Fatal(err)
	}
	until.Received(t, isTold)
	wantNoted(t, report, "working")
}

func hasStates(want ...string) func(nodelink.AgentEvent) bool {
	return func(event nodelink.AgentEvent) bool {
		if len(want) > 0 && event.State == want[0] {
			want = want[1:]
		}
		return len(want) == 0
	}
}

func TestATurnThatBeginsByItselfIsATurn(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			folder := b.computer.Folder("app")
			id := b.start(b.request(name, folder, "wakes hang\nsay started"))
			b.waitForState(id, stateIdle)
			agenttest.FinishBackground(t, folder)
			b.waitFor(id, "the second turn is told", hasStates(stateWorking, stateIdle, stateWorking))
			if err := b.call(nodelink.MethodAgentInterrupt, nodelink.AgentInterrupt{SessionID: id, Run: 1}, nil); err != nil {
				t.Fatal(err)
			}
			events := b.waitFor(id, "the second turn is stopped", hasStates(stateWorking, stateIdle, stateWorking, stateIdle))
			if last := latest(events); !last.Interrupted || last.Detail != stoppedTurn {
				t.Fatalf("the stop is told as %+v", last)
			}
		})
	}
}
