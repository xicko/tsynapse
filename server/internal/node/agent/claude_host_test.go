//go:build darwin || linux

package agent

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type hostBench struct {
	mutex   sync.Mutex
	written []string
}

func (b *hostBench) write(message any) error {
	encoded, err := json.Marshal(message)
	b.mutex.Lock()
	defer b.mutex.Unlock()
	b.written = append(b.written, string(encoded))
	return err
}

func (b *hostBench) lines() []string {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.written
}

func TestTheHostOfClaudeAnswersOnlyWhatNobodyElseCan(t *testing.T) {
	t.Parallel()
	call := func(subtype, tool string) string {
		return `{"type":"control_request","request_id":"r1","request":{"subtype":"` + subtype + `","tool_name":"` + tool + `","input":{"command":"ls"}}}`
	}
	denied := `{"type":"control_response","response":{"subtype":"success","request_id":"r1","response":{"behavior":"deny","message":"The user denied this request."}}}`
	for name, test := range map[string]struct {
		line   string
		policy string
		asks   bool
		want   string
	}{
		"the hook answers a command":     {call("can_use_tool", "Bash"), policyAsk, true, ""},
		"no hook runs for the network":   {call("can_use_tool", "SandboxNetworkAccess"), policyEdit, true, denied},
		"a session that may only read":   {call("can_use_tool", "WebFetch"), policyReadOnly, true, denied},
		"something new":                  {call("mcp_message", ""), policyAsk, true, `{"type":"control_response","response":{"subtype":"error","request_id":"r1","error":"this client does not support the request"}}`},
		"a hub that knows no questions":  {call("can_use_tool", "WebFetch"), policyReadOnly, false, ""},
		"a question that is not a whole": {call("can_use_tool", "AskUserQuestion"), policyAsk, true, "was not answered: " + errUnclearQuestion.Error()},
	} {
		written := &hostBench{}
		talk := claude{}.converse(run{report: &notedReport{}, policy: test.policy, asks: test.asks}, written.write)
		talk.receive([]byte(test.line))
		got := strings.Join(written.lines(), "\n")
		if (test.want == "") != (got == "") || !strings.Contains(got, test.want) {
			t.Errorf("%s: claude received %q, want %q", name, got, test.want)
		}
	}
}

func TestAQuestionThatClaudeTakesBackGetsNoAnswer(t *testing.T) {
	t.Parallel()
	written, withdrawn := &hostBench{}, make(chan struct{})
	talk := claude{}.converse(run{report: &notedReport{}, policy: policyAsk, asks: true, decide: func(ctx context.Context, _ asking) nodelink.AgentDecision {
		<-ctx.Done()
		close(withdrawn)
		return nodelink.AgentDecision{Expired: true}
	}}, written.write)
	conversation, _ := talk.(*claudeConversation)
	talk.receive([]byte(`{"type":"control_request","request_id":"r1","request":{"subtype":"can_use_tool","tool_name":"AskUserQuestion","input":{"questions":[{"question":"Which?","options":[]}]}}}`))
	talk.receive([]byte(`{"type":"control_cancel_request","request_id":"r1"}`))
	<-withdrawn
	agenttest.Eventually(t, "nothing waits", func() bool {
		conversation.mutex.Lock()
		defer conversation.mutex.Unlock()
		return len(conversation.asked) == 0
	})
	if got := written.lines(); len(got) != 0 {
		t.Fatalf("claude received %q", got)
	}
}
