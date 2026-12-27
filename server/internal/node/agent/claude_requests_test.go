//go:build darwin || linux

package agent

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	forEver     = time.Hour
	wantsToMake = "use Bash {\"command\":\"make all\"}\nsay after"
)

func patient(patience time.Duration) func(*Executor) {
	return func(executor *Executor) { executor.timing.hook = patience }
}

func (b *bench) openRequests(id string) []claudeRequest {
	b.t.Helper()
	running := b.executor.find(id)
	if running == nil {
		return nil
	}
	running.mutex.Lock()
	talk, _ := running.conversation.(*claudeConversation)
	running.mutex.Unlock()
	if talk == nil {
		return nil
	}
	requests := talk.run.requests
	requests.mutex.Lock()
	defer requests.mutex.Unlock()
	var open []claudeRequest
	for _, known := range requests.open {
		open = append(open, *known)
	}
	return open
}

func (b *bench) answersLater() chan<- nodelink.AgentDecision {
	answers := make(chan nodelink.AgentDecision)
	b.answerWith(func(nodelink.AgentApproval) nodelink.AgentDecision { return <-answers })
	return answers
}

func (b *bench) waitForNoRequests(id string) {
	b.t.Helper()
	until.True(b.t, "nothing waits", func() bool { return len(b.openRequests(id)) == 0 })
}

func TestARequestRingsOnceWhicheverWayItComes(t *testing.T) {
	t.Parallel()
	for name, way := range map[string]struct {
		ways       string
		patience   time.Duration
		ringsFirst bool
	}{
		"the hook only":                       {"hook", forEver, true},
		"standard input only":                 {"host", 0, true},
		"the hook and then the other":         {"hook host", forEver, true},
		"the hook in time":                    {"host hook", forEver, false},
		"the hook after the owner was called": {"host hook", 0, true},
	} {
		for kind, answer := range map[string]nodelink.AgentDecision{"yes": {Allowed: true}, "no": {Reason: "not today"}} {
			t.Run(name+" "+kind, func(t *testing.T) {
				t.Parallel()
				b := startBench(t, patient(way.patience))
				answers, folder := b.answersLater(), b.computer.Folder("app")
				id := b.start(b.requestThatAsks(claudeName, folder, "requests "+way.ways+"\n"+wantsToMake))
				first, second, isTwice := strings.Cut(way.ways, " ")
				if isTwice {
					b.waitForMessage(id, "asked the "+first)
				}
				if way.ringsFirst {
					b.waitForRequests(1)
				}
				if isTwice {
					if !way.ringsFirst && len(b.hub.requests()) != 0 {
						t.Fatal("the owner was called before the hook had its time")
					}
					agenttest.GoOn(t, folder)
					b.waitForMessage(id, "asked the "+second)
					until.True(t, "both are one request", func() bool {
						open := b.openRequests(id)
						return len(open) == 1 && open[0].isHooked && open[0].call != nil
					})
				}
				answers <- answer
				b.waitForMessage(id, "after")
				b.waitForState(id, stateIdle)
				b.waitForNoRequests(id)
				asked := b.hub.requests()
				if len(asked) != 1 || asked[0].Tool != "Bash" || asked[0].Summary != "command: make all" || asked[0].Kind != "" {
					t.Fatalf("the hub was asked %+v", asked)
				}
				if agenttest.Used(t, folder, "Bash") != answer.Allowed {
					t.Fatalf("the command ran = %t", !answer.Allowed)
				}
				if !answer.Allowed && !slices.ContainsFunc(b.hub.received(id), func(event nodelink.AgentEvent) bool { return event.Text == denial(answer.Reason) }) {
					t.Fatal("the agent does not know why")
				}
			})
		}
	}
}

func TestAStopTakesARequestBackWhicheverWayItCame(t *testing.T) {
	t.Parallel()
	for name, way := range map[string]struct {
		ways     string
		patience time.Duration
		rings    bool
	}{
		"before the owner was called": {"host hook", forEver, false},
		"after the owner was called":  {"host hook", 0, true},
		"with the hook":               {"hook host", forEver, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, patient(way.patience))
			folder := b.computer.Folder("app")
			id := b.start(b.requestThatAsks(claudeName, folder, "requests "+way.ways+"\n"+wantsToMake))
			first, _, _ := strings.Cut(way.ways, " ")
			b.waitForMessage(id, "asked the "+first)
			var asked []nodelink.AgentApproval
			if way.rings {
				asked = b.waitForRequests(1)
			}
			if err := b.call(nodelink.MethodAgentInterrupt, nodelink.AgentInterrupt{SessionID: id, Run: 1}, nil); err != nil {
				t.Fatal(err)
			}
			b.waitFor(id, "the turn is stopped", func(event nodelink.AgentEvent) bool { return event.Interrupted && event.State == stateIdle })
			if way.rings {
				b.waitForStop(id, asked[0])
			}
			b.waitForNoRequests(id)
			if len(b.hub.requests()) != len(asked) || agenttest.Used(t, folder, "Bash") {
				t.Fatalf("the hub was asked %+v", b.hub.requests())
			}
		})
	}
}

func TestTheRulesOfTheSessionHoldWithoutTheHook(t *testing.T) {
	t.Parallel()
	const twice = "use Bash {\"command\":\"make all\"}\n"
	forSession := nodelink.AgentDecision{Allowed: true, ForSession: true}
	for name, test := range map[string]struct {
		script   string
		change   func(*nodelink.AgentStart)
		patience time.Duration
		answer   nodelink.AgentDecision
		rings    int
		told     string
		detail   string
	}{
		"only reading":            {`use WebFetch {"url":"https://example.com"}`, func(request *nodelink.AgentStart) { request.ApprovalPolicy = policyReadOnly }, forEver, forSession, 0, denial(onlyReads), ""},
		"planning":                {twice, func(request *nodelink.AgentStart) { request.Plans = true }, 0, forSession, 0, denial(unplanned), ""},
		"nobody answers":          {twice, nil, 0, nodelink.AgentDecision{Expired: true}, 1, denial(""), unansweredDetail},
		"a network request":       {`use SandboxNetworkAccess {"host":"example.com"}`, nil, forEver, forSession, 1, "SandboxNetworkAccess finished", ""},
		"a yes without a folder":  {twice + twice, nil, 0, forSession, 2, "Bash finished", ""},
		"a name that is too long": {"use " + strings.Repeat("x", nameLimit+1) + " {}", nil, 0, forSession, 0, denial("the name of the tool is too long to show"), ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, patient(test.patience))
			b.answerWith(func(nodelink.AgentApproval) nodelink.AgentDecision { return test.answer })
			request := b.requestThatAsks(claudeName, b.computer.Folder("app"), "requests host\n"+test.script)
			if test.change != nil {
				test.change(&request)
			}
			id := b.start(request)
			events := b.waitForState(id, stateIdle)
			if !slices.ContainsFunc(events, func(event nodelink.AgentEvent) bool { return event.Kind == "result" && event.Text == test.told }) {
				t.Fatalf("the agent was not told %q: %q", test.told, outline(events))
			}
			if last := latest(events); last.Detail != test.detail {
				t.Fatalf("the turn ended with %+v", last)
			}
			asked := b.hub.requests()
			if len(asked) != test.rings || slices.ContainsFunc(asked, func(request nodelink.AgentApproval) bool { return request.Repeatable }) {
				t.Fatalf("the hub was asked %+v", asked)
			}
			b.waitForNoRequests(id)
		})
	}
}

type counterBench struct {
	*claudeRequests
	t       *testing.T
	rang    chan asking
	answers chan nodelink.AgentDecision
}

type heardAnswer struct {
	from     string
	decision nodelink.AgentDecision
	decided  bool
}

func newCounter(t *testing.T, patience time.Duration) counterBench {
	b := counterBench{t: t, rang: make(chan asking, 10), answers: make(chan nodelink.AgentDecision)}
	b.claudeRequests = newClaudeRequests(patience, func(ctx context.Context, asked asking) nodelink.AgentDecision {
		b.rang <- asked
		select {
		case decision := <-b.answers:
			return decision
		case <-ctx.Done():
			return nodelink.AgentDecision{Reason: "taken back"}
		}
	})
	t.Cleanup(b.close)
	return b
}

func wants(command, useID string) permissionRequest {
	return permissionRequest{Tool: "Bash", Folder: "/work", Input: json.RawMessage(command), UseID: useID}
}

func (b counterBench) calledBy(id string, request permissionRequest, heard chan<- heardAnswer) {
	b.calls(request, id, func(decision nodelink.AgentDecision) { heard <- heardAnswer{id, decision, true} })
}

func (b counterBench) hookedBy(id string, request permissionRequest, heard chan<- heardAnswer) {
	before := b.hookCount()
	go func() {
		decision, isDecided := b.hooks(b.t.Context(), request)
		heard <- heardAnswer{id, decision, isDecided}
	}()
	until.True(b.t, "the hook is there", func() bool { return b.hookCount() > before })
}

func (b counterBench) hookCount() int {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	count := 0
	for _, known := range b.open {
		if known.isHooked {
			count++
		}
	}
	return count
}

func (b counterBench) wantQuiet() {
	b.t.Helper()
	until.True(b.t, "nothing is open", func() bool {
		b.mutex.Lock()
		defer b.mutex.Unlock()
		return len(b.open) == 0
	})
	if len(b.rang) != 0 {
		b.t.Fatalf("%d requests ring again", len(b.rang))
	}
}

func TestTheHookIsMatchedByItsToolCall(t *testing.T) {
	t.Parallel()
	b, heard := newCounter(t, forEver), make(chan heardAnswer, 4)
	b.calledBy("first", wants(`{"command":"ls"}`, "one"), heard)
	b.calledBy("second", wants(`{"command":"ls"}`, "two"), heard)
	b.hookedBy("hook", wants(`{"command":"ls"}`, "two"), heard)
	until.Received(t, b.rang)
	b.answers <- nodelink.AgentDecision{Allowed: true}
	if got := until.Received(t, heard); got.from != "hook" || !got.decision.Allowed {
		t.Fatalf("heard %+v", got)
	}
	b.withdraws("second")
	b.withdraws("first")
	b.wantQuiet()
}

func TestTheSameInputIsOneRequestHoweverItIsWritten(t *testing.T) {
	t.Parallel()
	written := wants(`{"command":"a && b","timeout":10}`, "one").identity()
	if !written.matches(wants(` {"timeout": 10, "command":"a \u0026\u0026 b"}`, "").identity()) {
		t.Fatal("the same request rings twice")
	}
	for name, other := range map[string]permissionRequest{
		"another input": wants(`{"command":"a && b","timeout":11}`, ""),
		"another call":  wants(`{"command":"a && b","timeout":10}`, "two"),
		"no input":      wants(``, ""),
		"another tool":  {Tool: "PowerShell", Input: json.RawMessage(`{"command":"a && b","timeout":10}`)},
	} {
		if written.matches(other.identity()) {
			t.Errorf("%s is the same request", name)
		}
	}
}

func TestAHookAfterTheAnswerDoesNotRingAgain(t *testing.T) {
	t.Parallel()
	b, heard := newCounter(t, 0), make(chan heardAnswer, 4)
	command := wants(`{"command":"ls"}`, "")
	b.calledBy("host", command, heard)
	until.Received(t, b.rang)
	b.answers <- nodelink.AgentDecision{Allowed: true}
	if got := until.Received(t, heard); got.from != "host" || !got.decision.Allowed {
		t.Fatalf("heard %+v", got)
	}
	if _, isDecided := b.hooks(t.Context(), command); isDecided {
		t.Fatal("a late hook got an answer that was meant for another request")
	}
	b.wantQuiet()
	b.hookedBy("hook", command, heard)
	until.Received(t, b.rang)
	b.answers <- nodelink.AgentDecision{Allowed: true}
	if got := until.Received(t, heard); got.from != "hook" || !got.decided {
		t.Fatalf("heard %+v", got)
	}
	b.wantQuiet()
}

func TestAnAnswerThatTheHookLosesComesTheOtherWay(t *testing.T) {
	t.Parallel()
	b, heard := newCounter(t, 0), make(chan heardAnswer, 4)
	command := wants(`{"command":"ls"}`, "")
	b.hookedBy("hook", command, heard)
	until.Received(t, b.rang)
	b.calledBy("host", command, heard)
	b.answers <- nodelink.AgentDecision{Allowed: true}
	from := []string{until.Received(t, heard).from, until.Received(t, heard).from}
	slices.Sort(from)
	if !slices.Equal(from, []string{"hook", "host"}) {
		t.Fatalf("heard from %q", from)
	}
	b.wantQuiet()
}

func TestARequestGoesOnWhenItsHookBreaksOff(t *testing.T) {
	t.Parallel()
	b, heard := newCounter(t, forEver), make(chan heardAnswer, 4)
	command := wants(`{"command":"ls"}`, "")
	b.calledBy("host", command, heard)
	ctx, breakOff := context.WithCancel(t.Context())
	breakOff()
	if _, isDecided := b.hooks(ctx, command); isDecided {
		t.Fatal("a broken hook got an answer")
	}
	until.Received(t, b.rang)
	b.answers <- nodelink.AgentDecision{Allowed: true}
	if got := until.Received(t, heard); got.from != "host" || !got.decision.Allowed {
		t.Fatalf("heard %+v", got)
	}
	b.wantQuiet()
}

func TestOneYesAllowsOneOfTwoEqualRequests(t *testing.T) {
	t.Parallel()
	b, heard := newCounter(t, forEver), make(chan heardAnswer, 4)
	b.calledBy("host of A", wants(`{"command":"ls"}`, "A"), heard)
	b.calledBy("host of B", wants(`{"command":"ls"}`, "B"), heard)
	b.hookedBy("hook of B", wants(`{"command":"ls"}`, ""), heard)
	until.Received(t, b.rang)
	b.hookedBy("hook of A", wants(`{"command":"ls"}`, ""), heard)
	until.Received(t, b.rang)
	b.answers <- nodelink.AgentDecision{Allowed: true}
	allowed, other := until.Received(t, heard), map[string]string{"hook of A": "B", "hook of B": "A"}
	b.withdraws("host of " + strings.TrimPrefix(allowed.from, "hook of "))
	b.answers <- nodelink.AgentDecision{Reason: "once is enough"}
	denied := until.Received(t, heard)
	if !allowed.decision.Allowed || denied.decision.Allowed || denied.from != "hook of "+other[allowed.from] {
		t.Fatalf("heard %+v and %+v", allowed, denied)
	}
	b.withdraws("host of " + other[allowed.from])
	b.wantQuiet()
}
