//go:build darwin || linux

package agent

import (
	"os"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) endedWith(provider string) nodelink.AgentStart {
	b.t.Helper()
	request := b.request(provider, b.computer.Folder(provider), "say apple")
	b.start(request)
	events := b.waitForState(request.SessionID, stateIdle)
	if err := b.call(nodelink.MethodAgentStop, nodelink.AgentStop{SessionID: request.SessionID, Run: 1}, nil); err != nil {
		b.t.Fatal(err)
	}
	b.waitForState(request.SessionID, stateStopped)
	until.True(b.t, "the first run is over", func() bool { return b.executor.find(request.SessionID) == nil })
	for _, event := range events {
		if event.ResumeToken != "" {
			request.ResumeToken = event.ResumeToken
		}
	}
	for _, event := range b.hub.received(request.SessionID) {
		request.LastEvent = event.Number
	}
	request.Run, request.Prompt, request.MessageID = 2, "recall", "message-1"
	return request
}

func TestARunWithoutItsConversationIsRefusedAndStartsAnew(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	request := b.endedWith(claudeName)
	if err := os.Remove(agenttest.ConversationIn(claudeName, request.ResumeToken)); err != nil {
		t.Fatal(err)
	}
	if err := b.call(nodelink.MethodAgentStart, request, nil); !nodelink.HasCode(err, nodelink.CodeForgotten) {
		t.Fatalf("the start answers %v", err)
	}
	if events := b.hub.received(request.SessionID); events[len(events)-1].Number != request.LastEvent || b.executor.find(request.SessionID) != nil {
		t.Fatalf("the refused run left %+v", events[len(events)-1])
	}

	before := request.ResumeToken
	request.ResumeToken, request.Recap = "", "earlier you said pear"
	b.start(request)
	var told, answered []nodelink.AgentEvent
	b.waitFor(request.SessionID, "the end of the second run", func(event nodelink.AgentEvent) bool { return event.Run == 2 && event.State == stateIdle })
	for _, event := range b.hub.received(request.SessionID) {
		switch {
		case event.Run != 2:
		case event.Kind == "prompt":
			told = append(told, event)
		case event.Kind == "message":
			answered = append(answered, event)
		case event.ResumeToken == before:
			t.Error("the new conversation has the name of the old one")
		}
	}
	if len(told) != 1 || told[0].Text != "recall" || told[0].MessageID != "message-1" {
		t.Errorf("the hub was told of the prompts %+v", told)
	}
	if len(answered) != 1 || !strings.Contains(answered[0].Text, "earlier you said pear") || strings.Contains(answered[0].Text, "apple") {
		t.Errorf("the agent answered %+v", answered)
	}
}

func TestARunGoesOnWithAConversationThatIsThere(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	for _, provider := range []string{claudeName, codexName} {
		request := b.endedWith(provider)
		b.start(request)
		b.waitFor(request.SessionID, "the end of the second run", func(event nodelink.AgentEvent) bool { return event.Run == 2 && event.State == stateIdle })
		if answer := said(b.hub.received(request.SessionID), "message"); !strings.Contains(answer, "recalls say apple") {
			t.Errorf("%s answered %q", provider, answer)
		}
	}
}
