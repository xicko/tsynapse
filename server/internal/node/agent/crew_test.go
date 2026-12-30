//go:build darwin || linux

package agent

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

const managerTools = "You are the list_computers list_workers message_worker read_worker start_worker stop_worker wait_for_workers"

func (b *bench) waitForText(sessionID, text string) {
	b.t.Helper()
	b.waitFor(sessionID, "the message "+text, func(event nodelink.AgentEvent) bool { return event.Kind == "message" && event.Text == text })
}

func TestAnAgentGetsTheToolsOfItsRole(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	for _, provider := range []string{"claude", "codex"} {
		for role, tools := range map[string]string{
			nodelink.CrewManager: managerTools, nodelink.CrewWorker: "You are a message_manager name_work", nodelink.CrewNone: "", "": "no tools",
		} {
			request := b.request(provider, b.computer.Folder("app"), "crew\nsay looked")
			request.Crew = role
			sessionID := b.start(request)
			if tools != "" {
				b.waitForText(sessionID, tools)
			}
			b.waitForText(sessionID, "looked")
		}
		request := b.request(provider, b.computer.Folder("app"), "crew")
		request.Crew, request.ApprovalPolicy = nodelink.CrewManager, policyReadOnly
		b.waitForText(b.start(request), "no tools")
	}
}

func TestAToolGoesToTheHubWithTheSessionThatAsks(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	asked := make(chan nodelink.AgentCrewAsk, 1)
	b.hub.crew = func(_ context.Context, ask nodelink.AgentCrewAsk) (nodelink.AgentCrewAnswer, error) {
		asked <- ask
		return nodelink.AgentCrewAnswer{Text: "it works on laptop"}, nil
	}
	request := b.request("claude", b.computer.Folder("app"), `crew start_worker {"computer":"laptop","task":"fix it","name":"fix"}`)
	request.Crew = nodelink.CrewManager
	sessionID := b.start(request)
	b.waitForText(sessionID, "answered: it works on laptop")
	ask := until.Received(t, asked)
	if ask.SessionID != sessionID || ask.Run != 1 || ask.Tool != nodelink.CrewStartWorker || string(ask.Arguments) != `{"computer":"laptop","task":"fix it","name":"fix"}` {
		t.Fatalf("the hub was asked %+v with %s", ask, ask.Arguments)
	}
}

func TestAToolSaysWhyItFailed(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	b.hub.crew = func(_ context.Context, ask nodelink.AgentCrewAsk) (nodelink.AgentCrewAnswer, error) {
		switch ask.Tool {
		case nodelink.CrewListWorkers:
			return nodelink.AgentCrewAnswer{}, nodelink.Errorf(nodelink.CodeForbidden, "you no longer manage a project")
		case nodelink.CrewListComputers:
			return nodelink.AgentCrewAnswer{Text: "no computer is there", Failed: true}, nil
		default:
			return nodelink.AgentCrewAnswer{}, nodelink.ErrDisconnected
		}
	}
	request := b.request("codex", b.computer.Folder("app"), strings.Join([]string{
		"crew list_workers {}", "crew list_computers {}", `crew stop_worker {"worker":"fix"}`, `crew stop_worker {"who":"fix"}`, `crew message_manager {"text":"hi"}`,
	}, "\n"))
	request.Crew = nodelink.CrewManager
	sessionID := b.start(request)
	b.waitForText(sessionID, "failed: you no longer manage a project")
	b.waitForText(sessionID, "failed: no computer is there")
	b.waitForText(sessionID, "failed: "+errHubUnclear.Error())
	refused := 0
	b.waitFor(sessionID, "both refusals", func(event nodelink.AgentEvent) bool {
		if strings.HasPrefix(event.Text, "refused: ") || strings.HasPrefix(event.Text, "failed: validating") {
			refused++
		}
		return refused == 2
	})
}

func TestARoleChangesWhileTheAgentRuns(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	request := b.request("claude", b.computer.Folder("app"), "say ready")
	request.Crew = nodelink.CrewNone
	sessionID := b.start(request)
	b.waitForState(sessionID, stateIdle)
	if err := b.call(nodelink.MethodAgentCrewRole, nodelink.AgentCrewRole{SessionID: sessionID, Run: 1, Role: nodelink.CrewWorker}, nil); err != nil {
		t.Fatal(err)
	}
	if err := b.call(nodelink.MethodAgentSend, nodelink.AgentSend{SessionID: sessionID, Run: 1, Text: "crew"}, nil); err != nil {
		t.Fatal(err)
	}
	b.waitForText(sessionID, "message_manager name_work")
	for _, wrong := range []nodelink.AgentCrewRole{{SessionID: sessionID, Run: 2, Role: nodelink.CrewManager}, {SessionID: "unknown", Run: 1}} {
		if err := b.call(nodelink.MethodAgentCrewRole, wrong, nil); !nodelink.HasCode(err, nodelink.CodeNotFound) {
			t.Fatalf("the role of another run was changed: %v", err)
		}
	}
}

func TestTheTokenOfTheToolsIsInNoArgument(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	for _, provider := range []string{"claude", "codex"} {
		request := b.request(provider, b.computer.Folder("app"), "arguments\nvariables")
		request.Crew = nodelink.CrewManager
		sessionID := b.start(request)
		events := b.waitFor(sessionID, "the variables", func(event nodelink.AgentEvent) bool {
			return strings.Contains(event.Text, "AGENT_CREW_TOKEN ") || strings.HasSuffix(event.Text, "AGENT_CREW_TOKEN")
		})
		index := slices.IndexFunc(events, func(event nodelink.AgentEvent) bool { return strings.Contains(event.Text, "/crew") })
		if provider == "codex" {
			if index >= 0 {
				t.Fatalf("the tools are among the arguments of codex: %s", events[index].Text)
			}
			continue
		}
		if index < 0 || !strings.Contains(events[index].Text, "AGENT_CREW_TOKEN") {
			t.Fatalf("%s was not told about the tools: %v", provider, outline(events))
		}
		if !strings.Contains(events[index].Text, `"mcp__tsynapse__*"`) {
			t.Fatal("Claude Code asks before it uses a tool of the project")
		}
	}
}

func TestAnAgentLeavesSomethingForTheOwner(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	b.hub.crew = func(_ context.Context, ask nodelink.AgentCrewAsk) (nodelink.AgentCrewAnswer, error) {
		return nodelink.AgentCrewAnswer{Text: "the hub got " + ask.Tool + string(ask.Arguments)}, nil
	}
	for _, provider := range []string{"claude", "codex"} {
		request := b.request(provider, b.computer.Folder("app"), `crew leave_for_owner {"kind":"try","text":"Open the page."}`)
		request.Crew, request.Leaves = nodelink.CrewNone, true
		sessionID := b.start(request)
		b.waitForText(sessionID, `answered: the hub got leave_for_owner{"kind":"try","text":"Open the page."}`)
		request = b.request(provider, b.computer.Folder("app"), "crew")
		request.Crew, request.Leaves, request.ApprovalPolicy = nodelink.CrewManager, true, policyReadOnly
		b.waitForText(b.start(request), "no tools")
	}
}

func TestTheChatShowsWhatWasLeft(t *testing.T) {
	t.Parallel()
	fields := []field{{name: "kind", value: "try"}, {name: "text", value: "Open the page."}}
	for tool, want := range map[string]string{
		"mcp__tsynapse__leave_for_owner": "Open the page.", "tsynapse.replace_left_for_owner": "Open the page.",
		"leave_for_owner": "", "mcp__other__leave_for_owner": "", "mcp__tsynapse__message_manager": "",
	} {
		if described := (run{}).describe("1", tool, actionOther, fields); described.about != want {
			t.Errorf("%s is about %q, want %q", tool, described.about, want)
		}
	}
}
