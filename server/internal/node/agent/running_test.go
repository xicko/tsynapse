//go:build darwin || linux

package agent

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) ran(id string) []string {
	var told []string
	for _, event := range b.hub.received(id) {
		if event.Running != nil {
			told = append(told, strings.TrimSpace(event.Running.Model+" "+event.Running.Effort))
		}
	}
	return told
}

func (b *bench) waitUntilItRuns(id, model string) {
	b.t.Helper()
	until.True(b.t, "the agent runs "+model, func() bool {
		told := b.ran(id)
		return len(told) > 0 && told[len(told)-1] == model
	})
}

func TestTheModelThatRunsIsTold(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	for provider, want := range map[string][]string{
		claudeName: {"claude-fake", "claude-fake medium", "sonnet", "sonnet high", "claude-other-5-6", "claude-other-5-6 high"},
		codexName:  {"gpt-fake medium", "sonnet high", "claude-other-5-6 high", "sonnet high"},
	} {
		id := b.start(b.request(provider, b.computer.Folder(provider), "helper\nsay one"))
		b.waitForRests(id, 1)
		b.waitUntilItRuns(id, want[slices.IndexFunc(want, func(told string) bool { return strings.HasSuffix(told, " medium") })])
		b.say(id, "helper\nsay two")
		b.waitForRests(id, 2)
		if err := b.adjust(id, choices{model: "sonnet", effort: "high", policy: policyAsk}); err != nil {
			t.Fatal(err)
		}
		b.say(id, "say three")
		b.waitForRests(id, 3)
		b.waitUntilItRuns(id, "sonnet high")
		b.say(id, "switch claude-other-5-6\nsay four")
		b.waitForRests(id, 4)
		b.waitUntilItRuns(id, "claude-other-5-6 high")
		b.say(id, "say five")
		b.waitForRests(id, 5)
		if told := b.ran(id); !slices.Equal(told, want) {
			t.Errorf("%s told %q, want %q", provider, told, want)
		}
	}
}

func TestOnlyTheConversationItselfNamesItsModel(t *testing.T) {
	t.Parallel()
	report, talk, _ := converseWithClaude(t)
	var written bytes.Buffer
	talk.write = func(message any) error { return json.NewEncoder(&written).Encode(message) }
	receive := func(lines ...string) {
		for _, line := range lines {
			talk.receive([]byte(line))
		}
	}
	answer := func(response string) {
		t.Helper()
		var asked claudeControl
		if err := json.NewDecoder(&written).Decode(&asked); err != nil || asked.Request["subtype"] != "get_settings" {
			t.Fatalf("asked %+v, %v", asked, err)
		}
		written.Reset()
		receive(strings.NewReplacer("ID", asked.ID).Replace(response))
	}
	const (
		success = `{"type":"control_response","response":{"subtype":"success","request_id":"ID","response":`
		refused = `{"type":"control_response","response":{"subtype":"error","request_id":"ID","error":"Unsupported control request subtype: get_settings"}}`
	)
	receive(`{"type":"system","subtype":"init","model":"claude-opus-5-6[1m]"}`)
	wantNoted(t, report, "runs claude-opus-5-6[1m]", "working")
	receive(`{"type":"assistant","message":{"model":"claude-opus-5-6","content":[]}}`)
	wantNoted(t, report)
	answer(success + `{"effective":{"model":"secret"},"applied":{"effort":"xhigh"}}}}`)
	wantNoted(t, report, "runs claude-opus-5-6[1m] xhigh")
	receive(
		`{"type":"assistant","message":{"model":"claude-opus-5-6","content":[]}}`,
		`{"type":"assistant","parent_tool_use_id":"t1","message":{"model":"claude-haiku-5-5","content":[]}}`,
		`{"type":"assistant","message":{"model":"<synthetic>","content":[]}}`,
	)
	wantNoted(t, report, "runs claude-opus-5-6[1m] xhigh")
	receive(`{"type":"assistant","message":{"model":"claude-sonnet-5-6","content":[]}}`)
	wantNoted(t, report, "runs claude-sonnet-5-6")
	answer(success + `{"applied":{"effort":null}}}}`)
	wantNoted(t, report, "runs claude-sonnet-5-6 none")
	receive(`{"type":"system","subtype":"init","model":"claude-fable-5-2","effort":"low"}`)
	wantNoted(t, report, "runs claude-fable-5-2 low", "working")
	receive(`{"type":"system","subtype":"init","model":"claude-fable-5-2"}`)
	answer(refused)
	wantNoted(t, report, "working", "runs claude-fable-5-2")
	receive(`{"type":"system","subtype":"init","model":"claude-opus-5-6"}`)
	wantNoted(t, report, "runs claude-opus-5-6", "working")
	if written.Len() > 0 {
		t.Fatalf("asked again: %s", written.String())
	}
}

func TestCodexNamesTheModelOfItsThread(t *testing.T) {
	t.Parallel()
	b := converseWithCodex(t, run{policy: policyAsk, directory: "/work"})
	b.want(`"method":"initialize"`)
	b.receive(`{"id":1,"result":{}}`)
	b.want(`"method":"initialized"`)
	b.want(`"method":"thread/start"`)
	b.receive(
		`{"id":2,"result":{"thread":{"id":"thr"},"model":"gpt-5.5-codex","reasoningEffort":"medium"}}`,
		`{"method":"thread/settings/updated","params":{"threadId":"other","threadSettings":{"model":"gpt-5.5-mini","effort":"low"}}}`,
	)
	wantNoted(t, b.report, "resume thr", "runs gpt-5.5-codex medium")
	if err := b.talk.adjust(t.Context(), choices{model: "gpt-6", policy: policyAsk}); err != nil {
		t.Fatal(err)
	}
	if err := b.talk.send(prompt{text: "one"}); err != nil {
		t.Fatal(err)
	}
	b.want(`"method":"turn/start"`, `"model":"gpt-6"`)
	b.receive(`{"id":3,"result":{"turn":{"id":"t1","status":"inProgress"}}}`)
	wantNoted(t, b.report, "working", "runs gpt-6", "working")
	b.receive(
		`{"method":"thread/settings/updated","params":{"threadId":"thr","threadSettings":{"model":"gpt-6","effort":"high"}}}`,
		`{"method":"model/rerouted","params":{"threadId":"thr","turnId":"t1","fromModel":"gpt-6","toModel":"gpt-5.5","reason":"highRiskCyberActivity"}}`,
		`{"method":"turn/completed","params":{"threadId":"thr","turn":{"id":"t1","status":"completed"}}}`,
	)
	wantNoted(t, b.report, "runs gpt-6 high", "runs gpt-5.5 high", "idle")
	if err := b.talk.adjust(t.Context(), choices{model: "gpt-5.5-codex", policy: policyAsk}); err != nil {
		t.Fatal(err)
	}
	if err := b.talk.send(prompt{text: "two"}); err != nil {
		t.Fatal(err)
	}
	b.want(`"method":"turn/start"`, `"model":"gpt-5.5-codex"`)
}

func TestAWrongNameOfAModelIsNotTold(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	id := b.start(b.request(claudeName, b.computer.Folder(claudeName), "say ready"))
	b.waitForRests(id, 1)
	b.waitUntilItRuns(id, "claude-fake medium")
	running := b.executor.find(id)
	before := len(b.hub.received(id))
	running.runs("", "high")
	running.runs("two words", "high")
	running.runs(strings.Repeat("m", nameLimit+1), "high")
	running.runs("claude-fake", "medium")
	running.runs("claude-next", "Not One")
	b.waitUntilItRuns(id, "claude-next")
	if added := b.hub.received(id)[before:]; len(slices.DeleteFunc(slices.Clone(added), func(event nodelink.AgentEvent) bool { return event.Running == nil })) != 1 {
		t.Fatalf("told %+v", added)
	}
}
