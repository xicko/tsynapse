//go:build darwin || linux

package agent

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func unknownIn(events []nodelink.AgentEvent) (told []nodelink.AgentUnknown) {
	for _, event := range events {
		if event.Unknown != nil {
			told = append(told, *event.Unknown)
		}
	}
	return told
}

func TestUnknownMessagesAreToldAtOnceAndCountedAtTheEndOfATurn(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	b.answerWith(func(nodelink.AgentApproval) nodelink.AgentDecision { return nodelink.AgentDecision{Allowed: true} })
	for provider, wanted := range map[string]struct{ sent, name, version string }{
		claudeName: {sent: "brand_new", name: "system/brand_new", version: agenttest.ClaudeVersion},
		codexName:  {sent: "thread/brandNew", name: "thread/brandNew", version: agenttest.CodexVersion},
	} {
		id := b.start(b.request(provider, b.computer.Folder(provider), strings.Repeat("emits "+wanted.sent+"\n", 3)+"say done"))
		told := unknownIn(b.waitForState(id, stateIdle))
		if len(told) != 2 || told[0].Version != wanted.version || !slices.Equal(told[0].Kinds, []nodelink.AgentUnknownKind{{Name: wanted.name, Count: 1}}) ||
			!slices.Equal(told[1].Kinds, []nodelink.AgentUnknownKind{{Name: wanted.name, Count: 2}}) {
			t.Errorf("%s: the hub hears of %+v", provider, told)
		}
		plain := b.start(b.request(provider, b.computer.Folder(provider), "say hello\nuse Bash {\"command\":\"ls\"}"))
		if told := unknownIn(b.waitForState(plain, stateIdle)); len(told) > 0 {
			t.Errorf("%s: an ordinary turn has the unknown messages %+v", provider, told)
		}
	}
}

func TestWhatCountsAsUnknown(t *testing.T) {
	t.Parallel()
	report, claude, _ := converseWithClaude(t)
	for _, line := range []string{
		`{"type":"system","subtype":"hook_started"}`, `{"type":"keep_alive"}`, `not json`,
		`{"type":"command_lifecycle","command_uuid":"one","state":"queued"}`, `{"type":"system","subtype":"vcs_state_changed"}`,
		`{"type":"system","subtype":"code_change_published"}`, `{"type":"system","subtype":"permission_check_status"}`,
		`{"type":"system","subtype":"dev_intent"}`,
		`{"type":"brand_new"}`, `{"type":5}`, `{}`,
		`{"type":"control_request","request_id":"one","request":{"subtype":"brand_new"}}`,
		`{"type":"control_request","request_id":"two","request":{"subtype":"elicitation"}}`,
	} {
		claude.receive([]byte(line))
	}
	wantNoted(t, report, "unknown brand_new", "unknown unreadable", "unknown ", "unknown control_request/brand_new")

	b := converseWithCodex(t, run{policy: policyEdit, directory: "/work"})
	b.report.noted = nil
	for _, line := range []string{
		`{"method":"warning","params":{}}`, `{"id":900,"method":"item/tool/call","params":{}}`, `{"id":901,"result":{}}`,
		`{"method":"thread/brandNew","params":{}}`, `{"id":902,"method":"item/brandNew/requestApproval","params":{}}`, `{"method":5}`, `{}`,
	} {
		b.talk.receive([]byte(line))
	}
	codex, _ := b.talk.(*codexConversation)
	codex.itemCompleted([]byte(`{"type":"reasoning"}`), "")
	codex.itemCompleted([]byte(`{"type":"brandNew"}`), "")
	wantNoted(t, b.report, "unknown thread/brandNew", "unknown item/brandNew/requestApproval", "unknown unreadable", "unknown ", "unknown item/brandNew")
}

func TestTheHubHearsOfKnownKindsUnderTheNamesOfUnknownOnes(t *testing.T) {
	t.Parallel()
	for _, program := range knownKinds(false) {
		wanted := map[string][]string{
			claudeName: {"result", "system/permission_check_status", "control_request/elicitation"},
			codexName:  {"turn/started", "item/tool/call", "item/plan"},
		}[program.Provider]
		for _, name := range wanted {
			if !slices.Contains(program.Kinds, name) {
				t.Errorf("%s: the hub does not hear that %s is known", program.Provider, name)
			}
		}
	}
}

func TestARunNamesOnlySomeUnknownKinds(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	var script strings.Builder
	for number := range unknownKindsAtMost + 5 {
		script.WriteString("emits new_" + strconv.Itoa(number) + "\n")
	}
	told := unknownIn(b.waitForState(b.start(b.request(claudeName, b.computer.Folder("app"), script.String())), stateIdle))
	if len(told) != unknownKindsAtMost {
		t.Errorf("the hub hears %d times of unknown messages", len(told))
	}
}

func TestAnotherVersionSettlesWhatTheLastOneCouldNotRead(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	settled := func(links int) (names []string) {
		t.Helper()
		until.True(t, "the node compares itself with the hub", func() bool {
			b.hub.mutex.Lock()
			defer b.hub.mutex.Unlock()
			return len(b.hub.reports) == links && !b.executor.isNewRelease()
		})
		b.unlink()
		report, _ := b.hub.lastReport()
		for _, program := range report.Known {
			names = append(names, program.Settled...)
		}
		return names
	}
	wanted := []string{"unreadable", "untyped", "control_request/untyped", "unreadable", "untyped", "item/untyped"}
	if names := settled(1); !slices.Equal(names, wanted) {
		t.Fatalf("the first link settles %q", names)
	}
	b.link()
	if names := settled(2); len(names) > 0 {
		t.Fatalf("the same version settles %q again", names)
	}
	if err := b.executor.state.WriteFile(comparedRelease, []byte("an older one"), 0o600); err != nil {
		t.Fatal(err)
	}
	b.link()
	if names := settled(3); !slices.Equal(names, wanted) {
		t.Fatalf("another version settles %q", names)
	}
}
