//go:build darwin || linux

package agent

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestACommandIsAllowedForTheRestOfTheSession(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			b.hub.set(func() {
				b.hub.answer = func(asked nodelink.AgentApproval) (nodelink.AgentDecision, error) {
					return nodelink.AgentDecision{Allowed: true, ForSession: strings.Contains(asked.Summary, "make test")}, nil
				}
			})
			test, other, change := `use Bash {"command":"make test"}`, `use Bash {"command":"make test all"}`, `use Edit {"file_path":"a","diff":"b"}`
			script := strings.Join([]string{test, test, test, other, change, change, "say done"}, "\n")
			request := b.request(name, b.computer.Folder("app"), script)
			id := b.start(request)
			events := b.waitForState(id, stateIdle)
			asked := b.hub.requests()
			if len(asked) != 4 {
				t.Fatalf("%d requests reached the hub: %+v", len(asked), asked)
			}
			for index, repeatable := range []bool{true, true, false, false} {
				if asked[index].Repeatable != repeatable {
					t.Errorf("request %d is repeatable = %t: %s", index, asked[index].Repeatable, asked[index].Summary)
				}
			}
			told := slices.DeleteFunc(events, func(event nodelink.AgentEvent) bool { return event.Detail != repeatDetail })
			if len(told) != 2 || told[0].State != "" || told[0].Tool == "" {
				t.Fatalf("the timeline tells of %+v", told)
			}
		})
	}
}

func TestAYesForTheSessionEndsWithItsProgram(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	b.hub.set(func() {
		b.hub.answer = func(nodelink.AgentApproval) (nodelink.AgentDecision, error) {
			return nodelink.AgentDecision{Allowed: true, ForSession: true}, nil
		}
	})
	folder, script := b.computer.Folder("app"), `use Bash {"command":"make test"}`
	for range 2 {
		id := b.start(b.request(claudeName, folder, script))
		b.waitForState(id, stateIdle)
	}
	if asked := b.hub.requests(); len(asked) != 2 {
		t.Fatalf("another program was allowed by the same yes: %+v", asked)
	}
}

func TestOnlyTheSameCommandIsARepeat(t *testing.T) {
	t.Parallel()
	ask := func(tool, folder, input string) string {
		return claudeAsking(permissionRequest{Tool: tool, Folder: folder, Input: json.RawMessage(input)}).repeat
	}
	allowed := ask("Bash", "/work", `{"command":"make test","description":"Run the tests"}`)
	if allowed == "" || allowed != ask("Bash", "/work", `{"description":"Run them again","command":"make test"}`) {
		t.Fatal("the same command with another description is asked again")
	}
	for name, other := range map[string]string{
		"another command":      ask("Bash", "/work", `{"command":"make test "}`),
		"another folder":       ask("Bash", "/work/other", `{"command":"make test"}`),
		"another shell":        ask("PowerShell", "/work", `{"command":"make test"}`),
		"in the background":    ask("Bash", "/work", `{"command":"make test","run_in_background":true}`),
		"without the sandbox":  ask("Bash", "/work", `{"command":"make test","dangerouslyDisableSandbox":true}`),
		"fields in one string": ask("Bash", "/work", `{"command":"make test\",\"timeout\",\"1"}`),
	} {
		if other == "" || other == allowed {
			t.Errorf("%s counts as the same command", name)
		}
	}
	for name, never := range map[string]string{
		"another tool": ask("WebFetch", "/work", `{"command":"make test"}`),
		"no command":   ask("Bash", "/work", `{"command":" "}`),
		"no folder":    ask("Bash", "", `{"command":"make test"}`),
		"no input":     ask("Bash", "/work", `7`),
	} {
		if never != "" {
			t.Errorf("%s can be repeated", name)
		}
	}
	request := codexRequest{Command: "make test", Folder: "/work"}
	shown := []field{{"command", "make test"}}
	if codexAsking(codexCommand, request, shown, nil).repeat == "" {
		t.Error("a command of codex cannot be repeated")
	}
	if codexAsking(codexCommand, request, shown, []field{{"extra", "x"}}).repeat != "" || codexAsking(codexNetwork, request, shown, nil).repeat != "" {
		t.Error("an unusual request of codex can be repeated")
	}
}
