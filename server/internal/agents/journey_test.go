//go:build darwin || linux

package agents_test

import (
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/agents"
	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
)

func lastSequence(events []agents.AgentEvent) string {
	if len(events) == 0 {
		return "0"
	}
	return strconv.FormatInt(events[len(events)-1].Sequence, 10)
}

func target(nodeID, provider, folder string) agents.AgentTarget {
	return agents.AgentTarget{NodeID: nodeID, Provider: provider, Directory: folder}
}

func TestAPhoneFollowsAgentsOnSeveralComputers(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	workshop, attic := agenttest.Install(t), agenttest.Install(t)
	s.startNode("workshop", workshop)
	s.startNode("attic", attic)
	folders := []string{workshop.Folder("app"), attic.Folder("app")}
	sessions := s.start(
		"say private words\nuse Bash {\"command\":\"make private-target\"}\nsay done",
		target("workshop", "claude", folders[0]),
		target("attic", "codex", folders[1]),
		target("cellar", "claude", folders[0]),
	)
	if last := sessions[2]; last.State != "failed" || last.Failure != "the computer is not connected" {
		t.Fatalf("the session on the missing computer is %+v", last)
	}
	for _, approval := range s.pending(2) {
		if approval.Summary != "command: make private-target" && !strings.HasPrefix(approval.Summary, "command: make private-target\nfolder: ") {
			t.Fatalf("the phone shows %q", approval.Summary)
		}
		decision := "allow"
		if approval.SessionID == sessions[1].ID {
			decision = "deny"
		}
		coretest.WantStatus(t, s.decide(approval.ID, decision), http.StatusOK)
	}
	for index, session := range sessions[:2] {
		s.waitForState(session.ID, "idle")
		if used := agenttest.Used(t, folders[index], "Bash"); used != (index == 0) {
			t.Errorf("on computer %d the tool ran = %v", index, used)
		}
		if got := messages(s.timeline(session.ID)); !slices.Equal(got, []string{"private words", "done"}) {
			t.Errorf("messages = %q", got)
		}
	}
	coretest.WantStatus(t, s.say(sessions[0].ID, "say more"), http.StatusAccepted)
	agenttest.Eventually(t, "the agent answers the second message", func() bool {
		return slices.Contains(messages(s.timeline(sessions[0].ID)), "more")
	})
	if strings.Contains(s.log.String(), "private") {
		t.Fatal("the log holds a prompt, an output or an argument")
	}
}

func TestARequestExpiresOnTheComputerToo(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	s.stopHub()
	s.window = 300 * time.Millisecond
	s.startHub()
	computer := agenttest.Install(t)
	s.startNode("workshop", computer)
	for provider, tool := range map[string]string{"claude": "Bash", "codex": "command"} {
		folder := computer.Folder(provider)
		id := s.start("use Bash {\"command\":\"make\"}\nsay I found another way", target("workshop", provider, folder))[0].ID
		session := s.waitForState(id, "idle")
		if session.Unanswered != tool || agenttest.Used(t, folder, "Bash") {
			t.Fatalf("%s: the tool ran without an answer, or the session says that nobody answered %q", provider, session.Unanswered)
		}
		if said := messages(s.timeline(id)); len(said) > 0 {
			t.Fatalf("%s worked around the missing answer: %q", provider, said)
		}
		coretest.WantStatus(t, s.say(id, "say again"), http.StatusAccepted)
		agenttest.Eventually(t, provider+" goes on", func() bool { return slices.Contains(messages(s.timeline(id)), "again") })
		if session := s.waitForState(id, "idle"); session.Unanswered != "" {
			t.Fatalf("%s: a finished turn still says that nobody answered", provider)
		}
	}
}

func TestAHubRestartLosesNothing(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	computer := agenttest.Install(t)
	s.startNode("workshop", computer)
	asking, talking := computer.Folder("asking"), computer.Folder("talking")
	sessions := s.start("say ready\nawait", target("workshop", "claude", talking))
	waiting := s.start(`use Bash {"command":"make"}`, target("workshop", "claude", asking))[0].ID
	approval := s.pending(1)[0]
	coretest.WantStatus(t, s.say(sessions[0].ID, "flood 300"), http.StatusAccepted)
	s.stopHub()
	time.Sleep(50 * time.Millisecond)
	s.startHub()

	agenttest.Eventually(t, "the computer asks again", func() bool { return s.decide(approval.ID, "allow") == http.StatusOK })
	s.waitForState(waiting, "idle")
	if !agenttest.Used(t, asking, "Bash") {
		t.Fatal("the answer after the restart did not reach the agent")
	}
	s.waitForState(sessions[0].ID, "idle")
	got := messages(s.timeline(sessions[0].ID))
	if len(got) != 301 || got[0] != "ready" || got[1] != "message 1" || got[300] != "message 300" {
		t.Fatalf("got %d messages", len(got))
	}
	if sent := s.current.Load().fixture.Push.Sent(); slices.ContainsFunc(sent, func(message core.Message) bool { return message.Urgent }) {
		t.Fatal("the restarted hub asked twice")
	}
}

func TestANodeRestartEndsTheRunAndTheSessionGoesOn(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	computer := agenttest.Install(t)
	stop := s.startNode("workshop", computer)
	folder := computer.Folder("app")
	id := s.start("say first\nchildren\nhang", target("workshop", "claude", folder))[0].ID
	children := agenttest.Children(t, folder)
	s.waitForState(id, "working")
	stop()
	if slices.ContainsFunc(children, agenttest.IsRunning) {
		t.Fatal("a child process outlived its node")
	}
	coretest.WantStatus(t, s.say(id, "say too early"), http.StatusServiceUnavailable)

	s.startNode("workshop", computer)
	agenttest.Eventually(t, "the session goes on by itself", func() bool {
		return slices.ContainsFunc(s.timeline(id), func(event agents.AgentEvent) bool {
			return event.Kind == "prompt" && event.Detail == "automatic"
		})
	})
	s.waitForState(id, "idle")
	coretest.WantStatus(t, s.say(id, "say second"), http.StatusAccepted)
	agenttest.Eventually(t, "the agent answers", func() bool { return slices.Contains(messages(s.timeline(id)), "second") })
	if got := messages(s.timeline(id)); got[0] != "first" || got[len(got)-1] != "second" {
		t.Fatalf("messages = %q", got)
	}
}

func TestAnInterruptedTurnLeavesTheSessionIdle(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	computer := agenttest.Install(t)
	s.startNode("workshop", computer)
	folder := computer.Folder("app")
	id := s.start("interrupt make all", target("workshop", "codex", folder))[0].ID
	s.pending(1)
	agenttest.Interrupt(t, folder)
	agenttest.Eventually(t, "the request is withdrawn", func() bool {
		var page core.Page[agents.AgentApproval]
		coretest.WantStatus(t, s.get("/agent-approvals?status=denied", &page), http.StatusOK)
		return len(page.Items) == 1
	})
	s.waitForState(id, "idle")
	sent := s.current.Load().fixture.Push.Sent()
	if !slices.ContainsFunc(sent, func(message core.Message) bool { return message.Body == "Finished on workshop" }) {
		t.Fatalf("pushed %+v", sent)
	}
}

func TestStoppingFromAPhoneEndsEveryChild(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	computer := agenttest.Install(t)
	s.startNode("workshop", computer)
	for _, provider := range []string{"claude", "codex"} {
		folder := computer.Folder(provider)
		id := s.start("children\nuse Bash {\"command\":\"make\"}", target("workshop", provider, folder))[0].ID
		children := agenttest.Children(t, folder)
		approval := s.pending(1)[0]
		coretest.WantStatus(t, s.request(http.MethodPost, "/agent-sessions/"+id+"/stop", nil, nil), http.StatusAccepted)
		if slices.ContainsFunc(children, agenttest.IsRunning) {
			t.Fatalf("a child process of %s still runs", provider)
		}
		s.waitForState(id, "stopped")
		coretest.WantStatus(t, s.decide(approval.ID, "allow"), http.StatusConflict)
		if agenttest.Used(t, folder, "Bash") {
			t.Fatal("the tool ran after the stop")
		}
	}
}

func TestAStopWhileTheComputerIsAwayTakesEffectLater(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	computer := agenttest.Install(t)
	s.startNode("workshop", computer)
	folder := computer.Folder("app")
	id := s.start("children\nhang", target("workshop", "claude", folder))[0].ID
	children := agenttest.Children(t, folder)
	s.stopHub()
	s.startHub()
	coretest.WantStatus(t, s.request(http.MethodPost, "/agent-sessions/"+id+"/stop", nil, nil), http.StatusAccepted)
	agenttest.Eventually(t, "the agent ends once the computer is back", func() bool {
		return !slices.ContainsFunc(children, agenttest.IsRunning)
	})
	s.waitForState(id, "stopped")
}

func TestALinkOutOfTheAllowedFoldersIsRefused(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	computer := agenttest.Install(t)
	s.startNode("workshop", computer)
	computer.Link("escape", computer.Home)
	session := s.start("say hello", target("workshop", "claude", computer.Root+"/escape"))[0]
	if session.State != "failed" || !strings.Contains(session.Failure, "outside the folders") {
		t.Fatalf("the session is %+v", session)
	}
}

func TestAComputerThatIsNotTrustedRunsNothing(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	computer := agenttest.Install(t)
	s.startNode("workshop", computer)
	folder := computer.Folder("app")
	running := s.start("say first\nchildren\nhang", target("workshop", "claude", folder))[0].ID
	children := agenttest.Children(t, folder)
	s.waitForState(running, "working")
	s.stopHub()
	s.trusted = []string{"attic"}
	s.startHub()

	agenttest.Eventually(t, "the agent ends", func() bool { return !slices.ContainsFunc(children, agenttest.IsRunning) })
	refused := s.start("say hello", target("workshop", "claude", folder))[0]
	if refused.State != "failed" || !strings.Contains(refused.Failure, "does not use agent") {
		t.Fatalf("the session on a computer without trust is %+v", refused)
	}
	coretest.WantStatus(t, s.say(running, "go on"), http.StatusServiceUnavailable)

	s.stopHub()
	s.trusted = []string{"workshop"}
	s.startHub()
	s.waitForState(running, "failed")
	coretest.WantStatus(t, s.say(running, "say second"), http.StatusAccepted)
	s.waitForState(running, "idle")
	if got := messages(s.timeline(running)); !slices.Equal(got, []string{"first", "second"}) {
		t.Fatalf("messages = %q", got)
	}
}

func TestAPhoneSeesWhatWasChanged(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	computer := agenttest.Install(t)
	s.startNode("workshop", computer)
	inputs := map[string]string{
		"claude": `{"file_path":"private.txt","old_string":"one","new_string":"two"}`,
		"codex":  `{"file_path":"private.txt","diff":"@@ -10,1 +10,1 @@\n-one\n+two\n"}`,
	}
	for provider, input := range inputs {
		id := s.start("use Edit "+input, target("workshop", provider, computer.Folder(provider)))[0].ID
		coretest.WantStatus(t, s.decide(s.pending(1)[0].ID, "allow"), http.StatusOK)
		s.waitForState(id, "idle")
		calls := map[string][]agents.AgentEvent{}
		for _, event := range s.timeline(id) {
			if event.Call != "" {
				calls[event.Call] = append(calls[event.Call], event)
			}
		}
		want := agents.AgentChange{Kind: "change", Path: "private.txt", Added: 1, Removed: 1, Diff: "@@ -10,1 +10,1 @@\n-one\n+two"}
		for _, step := range calls {
			if len(step) != 2 || step[0].About != "private.txt" || step[0].Action != "edit" || len(step[1].Changes) != 1 || step[1].Changes[0] != want {
				t.Errorf("%s: the step is %+v", provider, step)
			}
		}
		if len(calls) != 1 {
			t.Errorf("%s: the timeline has %d steps, want 1", provider, len(calls))
		}
	}
	if strings.Contains(s.log.String(), "private") {
		t.Fatal("the log holds the name of a file")
	}
}
