package agents

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) forgets(token string) {
	plain := b.node.plainHandlers()[nodelink.MethodAgentStart]
	b.fixture.Nodes.Handlers[nodelink.MethodAgentStart] = func(nodeID string, parameters any) (any, error) {
		answer, err := plain(nodeID, parameters)
		if request, _ := parameters.(nodelink.AgentStart); err == nil && request.ResumeToken == token {
			return nil, nodelink.Errorf(nodelink.CodeForgotten, "the agent no longer has this conversation, start a new session")
		}
		return answer, err
	}
}

func (b *bench) details(id, kind string) []string {
	b.t.Helper()
	var details []string
	for _, event := range b.events(id) {
		if event.Kind == kind && event.Detail != "" {
			details = append(details, event.Detail)
		}
	}
	return details
}

func (b *bench) rested() string {
	b.t.Helper()
	b.fixture.Dependencies.Config.AllowedLogins = []string{phone.Login, coretest.Caller.Login}
	b.serve()
	b.linked(workshop)
	b.answerWith(nodelink.MethodAgentChanges, nodelink.AgentChanges{Files: []nodelink.AgentChangedFile{{Path: "parser.go"}}}, nil)
	id := b.startOne().ID
	b.deliver(id, nodelink.AgentEvent{Number: 1, Run: 1, Kind: "prompt", Text: "fix the private bug"}, state(2, 1, stateWorking), said(3, "the parser is done"),
		nodelink.AgentEvent{Number: 4, Run: 1, Kind: "prompt", Text: "use tabs"}, state(5, 1, stateIdle), state(6, 1, stateStopped))
	return id
}

func TestAForgottenConversationGoesOnInANewOne(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.rested()
	b.forgets("token")
	b.say(b.phone, id, "message-1", "and the tests?", http.StatusAccepted)
	b.say(b.phone, id, "message-1", "and the tests?", http.StatusAccepted)
	started := b.wantStarts(3)
	if started.Run != 2 || started.ResumeToken != "" || started.Prompt != "and the tests?" || uuid.Validate(started.MessageID) != nil {
		t.Fatalf("the computer was told %+v", started)
	}
	place := 0
	for _, part := range []string{recapOpening, "fix the private bug", "use tabs", "the parser is done", "- parser.go", recapEnd} {
		found := strings.Index(started.Recap[place:], part)
		if found < 0 {
			t.Fatalf("%q is missing or in the wrong place of\n%s", part, started.Recap)
		}
		place += found
	}
	if strings.Contains(started.Recap, "and the tests?") {
		t.Fatalf("the new message stands twice in\n%s", started.Recap)
	}
	begun := state(8, 2, stateWorking)
	begun.ResumeToken = "fresh"
	b.deliver(id, nodelink.AgentEvent{Number: 7, Run: 2, Kind: "prompt", Text: started.Prompt, MessageID: started.MessageID}, begun)
	b.wantWaiting(id)
	if told := b.details(id, "state"); !slices.Contains(told, "Claude Code no longer has the conversation, so a new one goes on with a summary of it") {
		t.Fatalf("the session says %q", told)
	}

	ended := state(9, 2, stateStopped)
	ended.ResumeToken = "fresh"
	b.deliver(id, ended)
	b.say(b.phone, id, "message-2", "go on", http.StatusAccepted)
	if next := b.wantStarts(4); next.Run != 3 || next.ResumeToken != "fresh" || next.Recap != "" {
		t.Fatalf("the computer was told %+v", next)
	}
}

func TestAForgottenConversationIsTriedOnceForEachMessage(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.rested()
	b.node.startErr = func(string) error {
		return nodelink.Errorf(nodelink.CodeForgotten, "the agent no longer has this conversation, start a new session")
	}
	before := b.session(id)
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/messages", map[string]any{"text": "go on"}).Code, http.StatusBadGateway)
	b.wantStarts(3)
	if after := b.session(id); after.State != before.State || after.Failure != before.Failure {
		t.Fatalf("the session changed from %+v to %+v", before, after)
	}
}

func TestAnInterruptedTurnGoesOnWithoutItsConversation(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.linked(workshop)
	id := b.startOne().ID
	b.deliver(id, state(1, 1, stateWorking), interrupted(2, 1, b.clock.read()))
	b.forgets("token")
	b.comesBack()
	b.goOn()
	b.goOn()
	if started := b.wantStarts(3); started.Prompt != restartPrompt || started.ResumeToken != "" || started.Recap == "" {
		t.Fatalf("the computer was told %+v", started)
	}
	if session := b.session(id); session.Continues != "" {
		t.Fatalf("the session still waits to go on: %+v", session)
	}
}
