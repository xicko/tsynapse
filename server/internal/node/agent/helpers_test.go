//go:build darwin || linux

package agent

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func ofHelper(state string) func(nodelink.AgentEvent) bool {
	return func(event nodelink.AgentEvent) bool {
		return event.Kind == nodelink.AgentHelperKind && event.Helper != nil && event.Helper.State == state
	}
}

func TestAHelperIsToldApartToTheHub(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, func(executor *Executor) { executor.timing.idle = 50 * time.Millisecond })
			folder := b.computer.Folder("app")
			b.answerWith(func(nodelink.AgentApproval) nodelink.AgentDecision { return nodelink.AgentDecision{Allowed: true} })
			id := b.start(b.request(name, folder, "delegate\nsay started"))
			b.waitForState(id, stateIdle)
			b.waitFor(id, "the helper has run its command", func(event nodelink.AgentEvent) bool { return event.Kind == "result" && event.HelperID != "" })
			time.Sleep(10 * 50 * time.Millisecond)
			agenttest.FinishBackground(t, folder)
			events := b.waitFor(id, "the helper finishes", ofHelper(nodelink.HelperFinished))
			until.True(t, "the process ends", func() bool { return b.executor.find(id) == nil })

			begun := events[slices.IndexFunc(events, func(event nodelink.AgentEvent) bool { return event.Kind == "tool" })]
			if begun.HelperID != "" || begun.Helper == nil || begun.Helper.ID == "" || begun.Helper.Task != agenttest.HelperTask || begun.Action != actionTask {
				t.Fatalf("the helper begins with %+v", begun)
			}
			var did []string
			for _, event := range events {
				switch {
				case event.HelperID == "" && (event.Text == agenttest.HelperAnswer || event.About == "cat settings.json"):
					t.Errorf("the agent seems to have done %+v", event)
				case event.HelperID != "" && event.HelperID != begun.Helper.ID:
					t.Errorf("%+v belongs to another helper", event)
				case event.HelperID != "":
					did = append(did, strings.TrimSpace(event.Kind+" "+event.About+event.Text))
				}
			}
			want := []string{"tool cat settings.json", "result cat settings.json{}", "helper " + agenttest.HelperAnswer, "helper"}
			if !slices.Equal(did, want) {
				t.Errorf("the helper did %q, want %q", did, want)
			}
		})
	}
}

func TestAHelperThatIsLeftEndsWithTheAgent(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			id := b.start(b.request(name, b.computer.Folder("app"), "delegate\nsay started"))
			b.waitForState(id, stateIdle)
			b.executor.shutDown(b.executor.running(), turnedOffReason)
			events := b.waitFor(id, "the helper is told as stopped", ofHelper(nodelink.HelperStopped))
			last := events[slices.IndexFunc(events, ofHelper(nodelink.HelperStopped))]
			if last.Detail != turnedOffReason || last.HelperID == "" {
				t.Fatalf("the helper ends with %+v", last)
			}
		})
	}
}

func TestARequestOfAHelperNamesItToTheHub(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	b.answerWith(func(nodelink.AgentApproval) nodelink.AgentDecision { return nodelink.AgentDecision{Allowed: true} })
	b.start(b.request(claudeName, b.computer.Folder("app"), "delegate\nuse Bash {\"command\":\"make\"}"))
	helpers := map[string]*nodelink.AgentHelperName{}
	for _, asked := range b.waitForRequests(2) {
		helpers[asked.Summary] = asked.Helper
	}
	if got := helpers["command: cat settings.json"]; got == nil || *got != (nodelink.AgentHelperName{Description: "Read the settings", Kind: "Explore"}) {
		t.Errorf("the request of the helper comes from %+v", got)
	}
	if got, isAsked := helpers["command: make"]; got != nil || !isAsked {
		t.Errorf("the request of the agent comes from %+v", got)
	}
}

func TestHelpersNeverHoldTheAgentUp(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	b.hub.set(func() { b.hub.failing = nodelink.Errorf(nodelink.CodeInternal, "the hub is away") })
	id := b.start(b.request(claudeName, b.computer.Folder("app"), "hang"))
	session := b.executor.find(id)
	fill(t, session.box, outboxEvents/2)
	session.tool(step{call: "r1", tool: "Read", helper: "a"}, "a")
	session.result(step{call: "r1", tool: "Read", helper: "a"}, stepResult{output: "a"})
	session.helperSays("a", "hello")
	if kept := session.box.aboutHelpers(); kept != 0 {
		t.Fatalf("%d events of a helper were kept while the hub is away", kept)
	}
	session.tool(step{call: "b", tool: "Agent", starts: nodelink.AgentHelper{ID: "b"}}, "")
	session.helper("b", nodelink.AgentHelper{State: nodelink.HelperFinished}, "done", "")
	if kept := session.box.aboutHelpers(); kept != 2 {
		t.Fatalf("%d events tell of the helper, want its start and its end", kept)
	}
}

func (o *outbox) aboutHelpers() int {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	count := 0
	for _, waiting := range o.pending {
		if waiting.event.HelperID != "" || waiting.event.Helper != nil {
			count++
		}
	}
	return count
}
