//go:build darwin || linux

package agent

import (
	"errors"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var names = []string{claudeName, codexName}

func TestASessionReportsWhatTheAgentDoes(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			script := "say hello\nuse Read {\"file_path\":\"notes.txt\"}\nsay bye"
			id := b.start(b.request(name, b.computer.Folder("app"), script))
			events := b.waitForState(id, stateIdle)
			wantInOrder(t, events)
			lines := outline(events)
			for _, want := range []string{"prompt " + script, "state working", "message hello", "message bye", "state idle"} {
				if !slices.Contains(lines, want) {
					t.Errorf("%q is missing from %q", want, lines)
				}
			}
			if lines[0] != "prompt "+script || lines[len(lines)-1] != "state idle" {
				t.Errorf("unexpected order %q", lines)
			}
			if !slices.IsSortedFunc([]string{"message hello", "message bye"}, func(a, b string) int {
				return slices.Index(lines, a) - slices.Index(lines, b)
			}) {
				t.Errorf("unexpected order %q", lines)
			}
			if !slices.ContainsFunc(events, func(event nodelink.AgentEvent) bool { return event.ResumeToken != "" }) {
				t.Error("the session cannot be resumed")
			}
		})
	}
}

func TestAMessageDuringATurnReachesTheAgent(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			id := b.start(b.request(name, b.computer.Folder("app"), "say ready\nawait"))
			b.waitFor(id, "the agent waits", func(event nodelink.AgentEvent) bool { return event.Text == "ready" })
			if err := b.call(nodelink.MethodAgentSend, nodelink.AgentSend{SessionID: id, Run: 1, Text: "say steered"}, nil); err != nil {
				t.Fatal(err)
			}
			events := b.waitForState(id, stateIdle)
			lines := outline(events)
			if slices.Index(lines, "prompt say steered") > slices.Index(lines, "message steered") || !slices.Contains(lines, "message steered") {
				t.Fatalf("the message did not steer the turn: %q", lines)
			}
			idle := 0
			for _, line := range lines {
				if line == "state idle" {
					idle++
				}
			}
			if idle != 1 {
				t.Fatalf("one turn went idle %d times: %q", idle, lines)
			}
		})
	}
}

func TestThePolicyDecidesWhoIsAsked(t *testing.T) {
	t.Parallel()
	tests := []struct {
		policy string
		tool   string
		asked  bool
		used   bool
	}{
		{policyAsk, "Read", false, true},
		{policyAsk, "Bash", true, true},
		{policyAsk, "Edit", true, true},
		{policyEdit, "Bash", true, true},
		{policyEdit, "Edit", false, true},
		{policyReadOnly, "Bash", false, false},
		{policyReadOnly, "Edit", false, false},
	}
	for _, name := range names {
		for _, test := range tests {
			t.Run(name+" "+test.policy+" "+test.tool, func(t *testing.T) {
				t.Parallel()
				b := startBench(t, nil)
				b.hub.set(func() {
					b.hub.answer = func(nodelink.AgentApproval) (nodelink.AgentDecision, error) {
						return nodelink.AgentDecision{Allowed: true}, nil
					}
				})
				folder := b.computer.Folder("app")
				request := b.request(name, folder, "use "+test.tool+` {"command":"make all","file_path":"a.txt"}`)
				request.ApprovalPolicy = test.policy
				b.waitForState(b.start(request), stateIdle)
				if asked := len(b.hub.requests()) > 0; asked != test.asked {
					t.Errorf("asked = %v, want %v", asked, test.asked)
				}
				if used := agenttest.Used(t, folder, test.tool); used != test.used {
					t.Errorf("used = %v, want %v", used, test.used)
				}
			})
		}
	}
}

func TestOnlyAClearYesAllowsATool(t *testing.T) {
	t.Parallel()
	answers := map[string]func(nodelink.AgentApproval) (nodelink.AgentDecision, error){
		"denied": func(nodelink.AgentApproval) (nodelink.AgentDecision, error) {
			return nodelink.AgentDecision{Reason: "not today"}, nil
		},
		"refused": func(nodelink.AgentApproval) (nodelink.AgentDecision, error) {
			return nodelink.AgentDecision{Allowed: true}, nodelink.Errorf(nodelink.CodeForbidden, "no")
		},
		"unreachable": func(nodelink.AgentApproval) (nodelink.AgentDecision, error) {
			return nodelink.AgentDecision{Allowed: true}, nodelink.ErrDisconnected
		},
		"broken": func(nodelink.AgentApproval) (nodelink.AgentDecision, error) {
			return nodelink.AgentDecision{Allowed: true}, errors.New("write to the link: closed")
		},
		"expired": func(nodelink.AgentApproval) (nodelink.AgentDecision, error) {
			return nodelink.AgentDecision{Expired: true}, nil
		},
		"silent": nil,
	}
	for _, name := range names {
		for kind, answer := range answers {
			t.Run(name+" "+kind, func(t *testing.T) {
				t.Parallel()
				b := startBench(t, soon(300*time.Millisecond))
				b.hub.set(func() { b.hub.answer = answer })
				folder := b.computer.Folder("app")
				id := b.start(b.request(name, folder, `use Bash {"command":"make all"}`))
				events := b.waitForState(id, stateIdle)
				if agenttest.Used(t, folder, "Bash") {
					t.Fatal("the tool ran without a yes")
				}
				failed := slices.ContainsFunc(events, func(event nodelink.AgentEvent) bool {
					return event.Kind == "result" && event.Detail == "failed"
				})
				if !failed {
					t.Fatalf("the refused tool is not reported as failed: %q", outline(events))
				}
				withdrawn := slices.ContainsFunc(events, func(event nodelink.AgentEvent) bool {
					return event.ApprovalID != "" && event.ApprovalID == b.hub.requests()[0].ID
				})
				if withdrawn == (kind == "denied" || kind == "expired") {
					t.Fatalf("withdrawn = %v after %s", withdrawn, kind)
				}
			})
		}
	}
}

func TestARequestSurvivesALostLink(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Folder("app")
	id := b.start(b.request(claudeName, folder, `use Bash {"description":"Build","command":"make all"}`))
	until.True(t, "the first request", func() bool { return len(b.hub.requests()) == 1 })
	b.unlink()
	b.hub.set(func() {
		b.hub.answer = func(nodelink.AgentApproval) (nodelink.AgentDecision, error) {
			return nodelink.AgentDecision{Allowed: true}, nil
		}
	})
	b.link()
	b.waitForState(id, stateIdle)
	asked := b.hub.requests()
	want := nodelink.AgentApproval{
		ID: asked[0].ID, SessionID: id, Run: 1, Tool: "Bash", Summary: "command: make all\ndescription: Build", Repeatable: true,
		Command: &nodelink.AgentShellCommand{Line: "make all", Main: folder, Folder: "."},
	}
	if len(asked) != 2 || !reflect.DeepEqual(asked, []nodelink.AgentApproval{want, want}) {
		t.Fatalf("the node asked %+v", asked)
	}
	if !agenttest.Used(t, folder, "Bash") {
		t.Fatal("the late yes did not reach the agent")
	}
}

func TestEventsArriveOnceAndInOrderAcrossALostLink(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	b.hub.set(func() { b.hub.forgetful = true })
	id := b.start(b.request(claudeName, b.computer.Folder("app"), "say ready\nawait"))
	b.waitFor(id, "the first events", func(event nodelink.AgentEvent) bool { return event.Text == "ready" })
	b.unlink()
	if err := b.call(nodelink.MethodAgentSend, nodelink.AgentSend{SessionID: id, Run: 1, Text: "flood 250"}, nil); err != nil {
		t.Fatal(err)
	}
	until.True(t, "the turn ends without a link", func() bool {
		running := b.executor.find(id)
		running.mutex.Lock()
		defer running.mutex.Unlock()
		return running.state == stateIdle
	})
	b.link()
	events := b.waitForState(id, stateIdle)
	wantInOrder(t, events)
	next := 1
	for _, event := range events {
		if event.Kind == "message" && event.Text != "ready" {
			if event.Text != "message "+strconv.Itoa(next) {
				t.Fatalf("message %d is %q", next, event.Text)
			}
			next++
		}
	}
	if next != 251 {
		t.Fatalf("got %d messages, want 250", next-1)
	}
}

func TestResumingContinuesTheSameSession(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			request := b.request(name, b.computer.Folder("app"), "say first\nhang")
			id := b.start(request)
			events := b.waitFor(id, "the first run", func(event nodelink.AgentEvent) bool { return event.Text == "first" })
			index := slices.IndexFunc(events, func(event nodelink.AgentEvent) bool { return event.ResumeToken != "" })
			if index < 0 {
				t.Fatal("no resume token")
			}
			request.Run, request.Prompt, request.ResumeToken, request.LastEvent = 2, "say second", events[index].ResumeToken, 3
			b.start(request)
			events = b.waitFor(id, "the second run", func(event nodelink.AgentEvent) bool { return event.Run == 2 && event.State == stateIdle })
			wantInOrder(t, events)
			if !slices.IsSortedFunc(events, func(a, b nodelink.AgentEvent) int { return int(a.Run - b.Run) }) {
				t.Fatalf("the runs overlap: %+v", events)
			}
			request.Run, request.Prompt = 1, "say stale"
			if err := b.call(nodelink.MethodAgentStart, request, nil); err == nil {
				t.Fatal("an older run started")
			}
			if err := b.call(nodelink.MethodAgentStop, nodelink.AgentStop{SessionID: id, Run: 1}, nil); err != nil {
				t.Fatal(err)
			}
			if b.executor.find(id) == nil {
				t.Fatal("a late stop of the first run ended the second")
			}
		})
	}
}

func TestAFailedTurnEndsTheSession(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			id := b.start(b.request(name, b.computer.Folder("app"), "fail the account has no credit"))
			events := b.waitForState(id, stateFailed)
			if last := latest(events); last.Detail != "the account has no credit" {
				t.Fatalf("the last event is %+v", last)
			}
			until.True(t, "the session ends", func() bool { return b.executor.find(id) == nil })
		})
	}
}

func TestACrashShowsTheLastOutputButDoesNotLogIt(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	id := b.start(b.request(claudeName, b.computer.Folder("app"), "say private words\ncrash secret trace"))
	events := b.waitForState(id, stateFailed)
	lines := outline(events)
	if !slices.Contains(lines, "error secret trace") {
		t.Fatalf("the output is missing: %q", lines)
	}
	if last := latest(events); last.Detail != endedReason+", exit status 3" {
		t.Fatalf("the last event is %+v", last)
	}
	for _, private := range []string{"private words", "secret trace"} {
		if strings.Contains(b.log.String(), private) {
			t.Fatalf("the log holds %q", private)
		}
	}
}

func TestAnIdleAgentIsClosedAndCanContinue(t *testing.T) {
	t.Parallel()
	b := startBench(t, func(executor *Executor) { executor.timing.idle = 50 * time.Millisecond })
	id := b.start(b.request(claudeName, b.computer.Folder("app"), "say hello"))
	events := b.waitForState(id, stateIdle)
	until.True(t, "the process ends", func() bool { return b.executor.find(id) == nil })
	err := b.call(nodelink.MethodAgentSend, nodelink.AgentSend{SessionID: id, Run: 1, Text: "say more"}, nil)
	var refused *nodelink.Error
	if !errors.As(err, &refused) || refused.Code != nodelink.CodeNotFound {
		t.Fatalf("send after the close = %v", err)
	}
	if before, after := outline(events), outline(b.hub.received(id)); !slices.Equal(before, after) {
		t.Fatalf("closing an idle agent added %q", after[len(before):])
	}
}
