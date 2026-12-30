package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

type codexBench struct {
	t      *testing.T
	report *notedReport
	talk   conversation
	asked  chan string
	answer chan nodelink.AgentDecision

	helpers chan string

	mutex   sync.Mutex
	written []string
	read    int
}

func converseWithCodex(t *testing.T, settings run) *codexBench {
	t.Helper()
	b := &codexBench{t: t, report: &notedReport{}, asked: make(chan string, 10), answer: make(chan nodelink.AgentDecision, 10), helpers: make(chan string, 10)}
	settings.report, settings.live = b.report, b.report
	settings.decide = func(ctx context.Context, asked asking) nodelink.AgentDecision {
		helper := ""
		if asked.helper != nil {
			helper = asked.helper.Description
		}
		select {
		case b.helpers <- helper:
		default:
		}
		b.asked <- asked.tool + "|" + asked.summary
		select {
		case decision := <-b.answer:
			return decision
		case <-ctx.Done():
			return nodelink.AgentDecision{}
		}
	}
	b.talk = codex{}.converse(settings, func(message any) error {
		encoded, err := json.Marshal(message)
		b.mutex.Lock()
		defer b.mutex.Unlock()
		b.written = append(b.written, string(encoded))
		return err
	})
	return b
}

func (b *codexBench) want(parts ...string) {
	b.t.Helper()
	var line string
	until.True(b.t, fmt.Sprintf("codex receives %q", parts), func() bool {
		b.mutex.Lock()
		defer b.mutex.Unlock()
		if b.read == len(b.written) {
			return false
		}
		line = b.written[b.read]
		b.read++
		return true
	})
	for _, part := range parts {
		if !strings.Contains(line, part) {
			b.t.Fatalf("codex received %s, want %s", line, part)
		}
	}
}

func (b *codexBench) wantSilence() {
	b.t.Helper()
	b.mutex.Lock()
	defer b.mutex.Unlock()
	if b.read != len(b.written) {
		b.t.Fatalf("codex received %q", b.written[b.read:])
	}
}

func (b *codexBench) receive(lines ...string) {
	for _, line := range lines {
		b.talk.receive([]byte(line))
	}
}

func (b *codexBench) begin() {
	b.t.Helper()
	b.want(`"method":"initialize"`, `"clientInfo"`)
	b.receive(`{"id":1,"result":{}}`)
	b.want(`"method":"initialized"`)
	b.want(`"method":"config/read"`, `"cwd":"/work"`, `"includeLayers":true`)
	b.wantSilence()
	b.receive(`{"id":2,"result":{"config":{"projects":{"/work":{"trust_level":"untrusted"}}}}}`)
}

func (b *codexBench) open() {
	b.t.Helper()
	b.begin()
	b.want(`"method":"thread/start"`, `"approvalsReviewer":"user"`, `"cwd":"/work"`, `"approvalPolicy":"on-request"`, `"sandbox":"read-only"`)
	b.receive(`{"id":3,"result":{"thread":{"id":"thr"}}}`)
}

func TestCodexStartsATurnAndSteersIt(t *testing.T) {
	t.Parallel()
	b := converseWithCodex(t, run{policy: policyAsk, directory: "/work"})
	if err := b.talk.send(prompt{text: "one"}); err != nil {
		t.Fatal(err)
	}
	b.open()
	b.want(`"method":"turn/start"`, `"text":"one"`, `"threadId":"thr"`)
	if err := b.talk.send(prompt{text: "two"}); err != nil {
		t.Fatal(err)
	}
	b.wantSilence()
	b.receive(`{"id":4,"result":{"turn":{"id":"t1","status":"inProgress"}}}`)
	b.want(`"method":"turn/steer"`, `"text":"two"`, `"expectedTurnId":"t1"`)
	b.receive(`{"method":"turn/completed","params":{"threadId":"other","turn":{"id":"t9","status":"completed"}}}`)
	b.receive(`{"method":"turn/completed","params":{"threadId":"thr","turn":{"id":"t1","status":"completed"}}}`)
	b.receive(`{"id":5,"error":{"code":-32600,"message":"no active turn"}}`)
	b.want(`"method":"turn/start"`, `"text":"two"`)
	b.receive(`{"id":6,"result":{"turn":{"id":"t2","status":"inProgress"}}}`, `{"method":"turn/completed","params":{"turn":{"id":"t2","status":"completed"}}}`)
	b.wantSilence()
	wantNoted(t, b.report, "working", "resume thr", "working", "working", "working", "idle")
}

func TestCodexResumesAThread(t *testing.T) {
	t.Parallel()
	b := converseWithCodex(t, run{policy: policyEdit, directory: "/work", resumeToken: "thr", model: "some-model"})
	b.begin()
	b.want(`"method":"thread/resume"`, `"threadId":"thr"`, `"approvalsReviewer":"user"`, `"sandbox":"workspace-write"`, `"model":"some-model"`)
	b.receive(`{"id":3,"error":{"code":-32600,"message":"thread not found"}}`)
	wantNoted(t, b.report, "fail codex did not open the conversation: thread not found")
}

func TestCodexRequestsWaitForAnAnswer(t *testing.T) {
	t.Parallel()
	b := converseWithCodex(t, run{policy: policyAsk, directory: "/work"})
	b.open()
	b.receive(`{"method":"turn/started","params":{"turn":{"id":"t1"}}}`)
	b.receive(`{"id":"r1","method":"item/commandExecution/requestApproval","params":{"itemId":"i","command":"make all","cwd":"/work","reason":"build"}}`)
	if got := until.Received(t, b.asked); got != "command|command: make all\nfolder: /work\nreason: build" {
		t.Fatalf("asked %q", got)
	}
	b.answer <- nodelink.AgentDecision{Allowed: true}
	b.want(`"id":"r1"`, `"decision":"accept"`)

	b.receive(
		`{"method":"item/started","params":{"item":{"type":"fileChange","id":"f","changes":[{"path":"a.go","kind":{"type":"update"},"diff":"-a\n+b"}]}}}`,
		`{"id":7,"method":"item/fileChange/requestApproval","params":{"itemId":"f","grantRoot":"/etc"}}`,
	)
	if got := until.Received(t, b.asked); got != "file change|writes below: /etc\nchanges: update: a.go\n  diff: -a\n    +b" {
		t.Fatalf("asked %q", got)
	}
	b.answer <- nodelink.AgentDecision{Reason: "use b.go"}
	b.want(`"id":7`, `"decision":"decline"`)
	b.want(`"method":"turn/steer"`, "use b.go")

	b.receive(`{"id":70,"method":"item/commandExecution/requestApproval","params":{"kind":"writeStdin","command":"yes","additionalPermissions":{"network":true},"proposedExecpolicyAmendment":["yes"],"future":null}}`)
	if got := until.Received(t, b.asked); got != "terminal input|terminal input: yes\nadditionalPermissions: {\"network\":true}" {
		t.Fatalf("asked %q", got)
	}
	b.answer <- nodelink.AgentDecision{}
	b.want(`"id":70`, `"decision":"decline"`)

	b.receive(`{"id":8,"method":"item/commandExecution/requestApproval","params":{"command":"curl","networkApprovalContext":{"host":"example.com","protocol":"https"}}}`)
	if got := until.Received(t, b.asked); got != "network access|host: example.com\nprotocol: https\ncommand: curl" {
		t.Fatalf("asked %q", got)
	}
	b.receive(`{"method":"serverRequest/resolved","params":{"threadId":"thr","requestId":8}}`)
	b.want(`"id":8`, `"decision":"decline"`)
	b.receive(`{"id":9,"method":"item/commandExecution/requestApproval","params":{"kind":"command","command":"ls"}}`)
	until.Received(t, b.asked)
	b.answer <- nodelink.AgentDecision{Allowed: true}
	b.want(`"id":9`, `"decision":"accept"`)
	b.wantSilence()
}

func TestCodexRequestsThatNobodyCanAnswerAreRefused(t *testing.T) {
	t.Parallel()
	b := converseWithCodex(t, run{policy: policyAsk, directory: "/work"})
	b.open()
	b.receive(`{"id":1,"method":"item/permissions/requestApproval","params":{"permissions":{"network":{"enabled":true}}}}`)
	b.want(`"id":1`, `"permissions":{}`)
	b.receive(`{"id":2,"method":"mcpServer/elicitation/request","params":{"message":"password?"}}`)
	b.want(`"id":2`, `"action":"decline"`)
	b.receive(`{"id":3,"method":"execCommandApproval","params":{"command":["ls"]}}`)
	b.want(`"id":3`, `"error"`)
	b.receive(`{"id":4,"method":"item/commandExecution/requestApproval","params":"broken"}`)
	b.want(`"id":4`, `"decision":"decline"`)
	b.receive(`{"id":5,"method":"item/commandExecution/requestApproval","params":{"kind":"humanCommand","command":"ls"}}`)
	b.want(`"id":5`, `"decision":"decline"`)

	readOnly := converseWithCodex(t, run{policy: policyReadOnly, directory: "/work"})
	readOnly.want(`"method":"initialize"`)
	readOnly.receive(`{"id":9,"method":"item/commandExecution/requestApproval","params":{"command":"ls"}}`)
	readOnly.want(`"id":9`, `"decision":"decline"`)
	if len(b.asked)+len(readOnly.asked) != 0 {
		t.Fatal("a person was asked")
	}
}

func TestCodexItemsBecomeEvents(t *testing.T) {
	t.Parallel()
	b := converseWithCodex(t, run{policy: policyAsk, directory: "/work"})
	b.open()
	b.report.noted = nil
	b.receive(
		`{"method":"item/completed","params":{"item":{"type":"agentMessage","text":"Hello"}}}`,
		`{"method":"item/completed","params":{"item":{"type":"reasoning","text":"hm"}}}`,
		`{"method":"item/started","params":{"item":{"type":"mcpToolCall","server":"db","tool":"query","arguments":{"query":"x"}}}}`,
		`{"method":"item/completed","params":{"item":{"type":"mcpToolCall","server":"db","tool":"query","status":"failed","error":{"message":"offline"}}}}`,
		`{"method":"item/completed","params":{"item":{"type":"commandExecution","status":"failed","aggregatedOutput":"oops\n","exitCode":2}}}`,
		`{"method":"error","params":{"error":{"message":"retrying"},"willRetry":true}}`,
		`{"method":"error","params":{"error":{"message":"overloaded"},"willRetry":false}}`,
		`{"method":"turn/completed","params":{"turn":{"id":"t1","status":"failed","error":{"message":"no credit"}}}}`,
	)
	wantNoted(t, b.report, "message Hello", "tool db.query query: x", "result db.query offline failed", "result command oops\nexit code 2 failed", "problem overloaded", "fail no credit")
}

func TestCodexTakesALimitedNumberOfMessages(t *testing.T) {
	t.Parallel()
	b := converseWithCodex(t, run{policy: policyAsk, directory: "/work"})
	for range codexQueueLength {
		if err := b.talk.send(prompt{text: "wait"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := b.talk.send(prompt{text: "one more"}); !isUnavailable(err) {
		t.Fatalf("message %d = %v", codexQueueLength+1, err)
	}
	b.open()
	b.want(`"method":"turn/start"`, `"text":"wait"`)
	if err := b.talk.send(prompt{text: "room again"}); err != nil {
		t.Fatal(err)
	}
}

func isUnavailable(err error) bool {
	var refused *nodelink.Error
	return errors.As(err, &refused) && refused.Code == nodelink.CodeUnavailable
}
