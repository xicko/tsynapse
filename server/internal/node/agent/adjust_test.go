//go:build darwin || linux

package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) adjust(id string, wanted choices) error {
	b.t.Helper()
	return b.call(nodelink.MethodAgentAdjust, nodelink.AgentAdjust{SessionID: id, Run: 1, Model: wanted.model, Effort: wanted.effort, ApprovalPolicy: wanted.policy}, nil)
}

func (b *bench) say(id, text string) {
	b.t.Helper()
	if err := b.call(nodelink.MethodAgentSend, nodelink.AgentSend{SessionID: id, Run: 1, Text: text}, nil); err != nil {
		b.t.Fatal(err)
	}
}

func (b *bench) waitForRests(id string, count int) {
	b.t.Helper()
	defer b.showsWhatCame(id)
	until.True(b.t, fmt.Sprintf("the agent rests %d times", count), func() bool {
		rests := 0
		for _, event := range b.hub.received(id) {
			if event.State == stateIdle {
				rests++
			}
		}
		return rests == count
	})
}

func TestARestingAgentTakesNewSettings(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	for provider, want := range map[string]struct{ before, after string }{
		claudeName: {"opus  default", "sonnet high acceptEdits"},
		codexName:  {"opus  on-request read-only", "sonnet high on-request workspace-write"},
	} {
		request := b.request(provider, b.computer.Folder(provider), "settings")
		request.Model = "opus"
		id := b.start(request)
		b.waitForMessage(id, want.before)
		b.waitForRests(id, 1)
		if err := b.adjust(id, choices{model: "sonnet", effort: "high", policy: policyEdit}); err != nil {
			t.Fatalf("%s: %v", provider, err)
		}
		b.say(id, "settings")
		b.waitForMessage(id, want.after)
		b.waitForRests(id, 2)
		b.say(id, "settings")
		b.waitForRests(id, 3)
		if got := outline(b.hub.received(id)); got[len(got)-2] != "message "+want.after {
			t.Fatalf("%s forgot its settings: %q", provider, got)
		}
	}
}

func TestAnAgentStartsWithItsEffort(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	for provider, want := range map[string]string{claudeName: "opus max acceptEdits", codexName: "opus max on-request workspace-write"} {
		request := b.request(provider, b.computer.Folder(provider), "settings")
		request.Model, request.Effort, request.ApprovalPolicy = "opus", "max", policyEdit
		b.waitForMessage(b.start(request), want)
	}
}

func TestAWorkingAgentTakesWhatItCanTakeNow(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Folder("claude")
	id := b.start(b.request(claudeName, folder, "say ready\nawait\nsettings\nuse Edit {}\nawait"))
	b.waitForMessage(id, "ready")
	if err := b.adjust(id, choices{model: "haiku", effort: "low", policy: policyEdit}); err != nil {
		t.Fatal(err)
	}
	b.say(id, "say go on")
	b.waitForMessage(id, "haiku low acceptEdits")
	until.True(t, "the edit needs no answer", func() bool { return agenttest.Used(t, folder, "Edit") })
	if err := b.adjust(id, choices{model: "haiku", effort: "low", policy: policyReadOnly}); !errors.Is(err, errOnlyAtRest) {
		t.Fatalf("a working agent became read-only: %v", err)
	}
	b.say(id, "say the end")
	b.waitForRests(id, 1)

	id = b.start(b.request(codexName, b.computer.Folder("codex"), "settings\nawait"))
	b.waitForMessage(id, "  on-request read-only")
	if err := b.adjust(id, choices{policy: policyReadOnly}); !errors.Is(err, errOnlyAtRest) {
		t.Fatalf("a turn went on with more than the session may do: %v", err)
	}
	if err := b.adjust(id, choices{model: "gpt-other", policy: policyEdit}); err != nil {
		t.Fatal(err)
	}
	b.say(id, "say the end")
	b.waitForRests(id, 1)
	b.say(id, "settings")
	b.waitForMessage(id, "gpt-other  on-request workspace-write")
}

func TestAnAgentThatCannotChangeStartsAgain(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	for name, test := range map[string]struct {
		prompt string
		wanted choices
	}{
		"to read only":       {"say hi", choices{policy: policyReadOnly}},
		"an older agent":     {"stiff", choices{model: "opus", policy: policyAsk}},
		"back to the normal": {"say hi", choices{policy: policyAsk}},
	} {
		request := b.request(claudeName, b.computer.Folder(strings.ReplaceAll(name, " ", "-")), test.prompt)
		if name == "back to the normal" {
			request.Effort = "high"
		}
		id := b.start(request)
		b.waitForRests(id, 1)
		if err := b.adjust(id, test.wanted); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if err := b.call(nodelink.MethodAgentSend, nodelink.AgentSend{SessionID: id, Run: 1, Text: "say more"}, nil); !nodelink.HasCode(err, nodelink.CodeNotFound) {
			t.Fatalf("%s: the program still runs: %v", name, err)
		}
		if events := b.hub.received(id); slices.ContainsFunc(events, func(event nodelink.AgentEvent) bool { return event.State == stateFailed || event.State == stateStopped }) {
			t.Fatalf("%s: the session ended: %q", name, outline(events))
		}
	}
	id := b.start(b.request(claudeName, b.computer.Folder("busy"), "stiff\nsay ready\nawait"))
	b.waitForMessage(id, "ready")
	if err := b.adjust(id, choices{policy: policyEdit}); !errors.Is(err, errOnlyAtRest) {
		t.Fatalf("a working agent that cannot change: %v", err)
	}
	b.say(id, "settings")
	b.waitForMessage(id, "  default")
}

func TestAWrongChangeIsRefused(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	id := b.start(b.request(claudeName, b.computer.Folder("app"), "say hi"))
	b.waitForRests(id, 1)
	for _, wanted := range []choices{{policy: "everything"}, {model: "--model", policy: policyAsk}, {effort: "High effort", policy: policyAsk}} {
		if err := b.adjust(id, wanted); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Errorf("%+v: %v", wanted, err)
		}
	}
	err := b.call(nodelink.MethodAgentAdjust, nodelink.AgentAdjust{SessionID: id, Run: 2, ApprovalPolicy: policyAsk}, nil)
	if !nodelink.HasCode(err, nodelink.CodeNotFound) {
		t.Fatalf("a run that does not exist was changed: %v", err)
	}
}

func TestAnUnansweredPermissionIsTakenBack(t *testing.T) {
	t.Parallel()
	var sent []claudeControl
	talk := claude{}.converse(run{policy: policyAsk, report: &notedReport{}}, func(message any) error {
		control, _ := message.(claudeControl)
		sent = append(sent, control)
		return nil
	})
	ended, cancel := contextThatEnded(t)
	defer cancel()
	if err := talk.adjust(ended, choices{policy: policyEdit}); !errors.Is(err, errNeedsRestart) {
		t.Fatalf("err = %v", err)
	}
	if len(sent) != 2 || sent[0].Request["mode"] != "acceptEdits" || sent[1].Request["mode"] != "default" {
		t.Fatalf("sent %+v", sent)
	}
}

func TestTheRoomOfAConversationIsTold(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	for _, provider := range []string{claudeName, codexName} {
		id := b.start(b.request(provider, b.computer.Folder(provider), "spend 50000\nspend 50001"))
		b.waitForRests(id, 1)
		b.say(id, compactMessage)
		b.waitForRests(id, 2)
		b.say(id, "say after")
		b.waitForMessage(id, "after")
		var told []string
		for _, event := range b.hub.received(id) {
			switch {
			case event.Room != nil:
				room, err := json.Marshal(event.Room)
				if err != nil {
					t.Fatal(err)
				}
				told = append(told, string(room))
			case event.Detail == shortenedDetail:
				told = append(told, "shortened")
			}
		}
		slices.Sort(told)
		if want := []string{`shortened`, `{"used":4000,"size":200000}`, `{"used":5000`}; len(told) != 3 || told[0] != want[0] || told[1] != want[1] || !strings.HasPrefix(told[2], want[2]) {
			t.Errorf("%s told %q", provider, told)
		}
	}
	var list nodelink.AgentProviders
	if err := b.call(nodelink.MethodAgentList, struct{}{}, &list); err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{claudeName: {"5 hours 42", "7 days 7", "7 days, Fable 9"}, codexName: {"5 hours 42", "7 days 7"}}
	for _, provider := range list.Providers {
		var limits []string
		for _, limit := range provider.Limits {
			limits = append(limits, limit.Name+" "+json.Number(jsonOf(t, limit.Used)).String())
		}
		if !slices.Equal(limits, want[provider.Name]) {
			t.Errorf("%s has the limits %q", provider.Name, limits)
		}
	}
}

func TestAConversationThatCannotBeShortenedSaysSo(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	id := b.start(b.request(codexName, b.computer.Folder("app"), "stiff"))
	b.waitForRests(id, 1)
	b.say(id, compactMessage)
	b.waitForRests(id, 2)
	b.say(id, "say still here")
	b.waitForMessage(id, "still here")
	if got := outline(b.hub.received(id)); !slices.Contains(got, "error the conversation could not be shortened. cannot compact now") {
		t.Fatalf("events = %q", got)
	}
	report, talk, _ := converseWithClaude(t)
	talk.receive([]byte(`{"type":"system","subtype":"status","status":null,"compact_result":"failed","compact_error":"Not enough messages."}`))
	talk.receive([]byte(`{"type":"system","subtype":"status","status":"compacting"}`))
	wantNoted(t, report, "problem the conversation could not be shortened. Not enough messages.")
}

func TestShorteningWaitsForTheTurn(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	id := b.start(b.request(codexName, b.computer.Folder("app"), "say ready\nawait"))
	b.waitForMessage(id, "ready")
	b.say(id, compactMessage)
	b.waitFor(id, "the message is taken", func(event nodelink.AgentEvent) bool { return event.Kind == "prompt" && event.Text == compactMessage })
	if err := b.call(nodelink.MethodAgentInterrupt, nodelink.AgentInterrupt{SessionID: id, Run: 1}, nil); err != nil {
		t.Fatal(err)
	}
	b.waitForRests(id, 1)
	b.say(id, compactMessage)
	b.waitFor(id, "the conversation is shortened", func(event nodelink.AgentEvent) bool { return event.Detail == shortenedDetail })
	b.waitForRests(id, 2)
}

func contextThatEnded(t *testing.T) (context.Context, context.CancelFunc) {
	t.Helper()
	ended, cancel := context.WithCancel(t.Context())
	cancel()
	return ended, cancel
}

func jsonOf(t *testing.T, value any) string {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded)
}
