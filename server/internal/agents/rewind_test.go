package agents

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func wrote(number int64, text, id string, begins bool) nodelink.AgentEvent {
	return nodelink.AgentEvent{Number: number, Run: 1, Kind: kindPrompt, Text: text, Said: &nodelink.AgentPromptPlace{ID: id, Begins: begins}}
}

func (b *bench) threeMessages() string {
	b.t.Helper()
	id := b.startOne().ID
	b.deliver(id,
		wrote(1, "fix the private bug", "a", true), state(2, 1, stateWorking), said(3, "apple"), state(4, 1, stateIdle),
		wrote(5, "second", "b", true), state(6, 1, stateWorking), wrote(7, "steered", "c", false), said(8, "banana"), state(9, 1, stateIdle),
		wrote(10, "third", "d", true), state(11, 1, stateWorking), said(12, "cherry"), state(13, 1, stateIdle),
	)
	return id
}

func (b *bench) sequenceOf(id, text string) int64 {
	b.t.Helper()
	events := b.events(id)
	found := slices.IndexFunc(events, func(event AgentEvent) bool { return event.Text == text })
	if found < 0 {
		b.t.Fatalf("nobody wrote %q", text)
	}
	return events[found].Sequence
}

func (b *bench) rewinds(answer nodelink.AgentRewound) *[]nodelink.AgentRewindAsk {
	var asked []nodelink.AgentRewindAsk
	b.fixture.Nodes.Handlers[nodelink.MethodAgentRewind] = func(_ string, parameters any) (any, error) {
		request, _ := parameters.(nodelink.AgentRewindAsk)
		asked = append(asked, request)
		if !request.Do {
			return nodelink.AgentRewound{Obstacle: answer.Obstacle}, nil
		}
		return answer, nil
	}
	return &asked
}

func (b *bench) lookAtRewind(id string, sequence int64) AgentRewind {
	b.t.Helper()
	response := b.phone.Get(fmt.Sprintf("/agent-sessions/%s/rewinds/%d", id, sequence))
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[AgentRewind](b.t, response.Body.Bytes())
}

func (b *bench) rewind(id string, sequence int64) AgentRewind {
	b.t.Helper()
	response := b.phone.Post("/agent-sessions/"+id+"/rewinds", map[string]any{"sequence": sequence})
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[AgentRewind](b.t, response.Body.Bytes())
}

func TestOnlyMessagesOfTheOwnerThatBeganATurnCanBeRewound(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.threeMessages()
	b.deliver(id, nodelink.AgentEvent{Number: 14, Run: 1, Kind: kindPrompt, Text: "from before the update"}, state(15, 1, stateIdle))
	var can []string
	for _, event := range b.events(id) {
		if event.Rewindable {
			can = append(can, event.Text)
		}
		if event.Forkable {
			t.Errorf("a new session can go on from %+v", event)
		}
	}
	if !slices.Equal(can, []string{"fix the private bug", "second", "third"}) {
		t.Fatalf("the owner can go back to %q", can)
	}
	for _, sequence := range []int64{b.sequenceOf(id, "apple"), 99} {
		if response := b.phone.Post("/agent-sessions/"+id+"/rewinds", map[string]any{"sequence": sequence}); response.Code != http.StatusNotFound {
			t.Errorf("going back to event %d gives %d", sequence, response.Code)
		}
	}
	for text, want := range map[string]string{"steered": rewindUnknown, "second": rewindUnknown} {
		if look := b.lookAtRewind(id, b.sequenceOf(id, text)); look.Obstacle != want {
			t.Errorf("%s: the look gives %+v", text, look)
		}
	}
}

func TestASessionForgetsWhatCameAfterAMessage(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.threeMessages()
	b.deliver(id, wrote(14, "again", "e", true), state(15, 1, stateWorking), nodelink.AgentEvent{Number: 16, Run: 1, Kind: kindState, State: stateFailed, Detail: "it broke", At: b.clock.read()})
	b.wantState(id, stateFailed)
	second := b.sequenceOf(id, "second")
	calls := b.rewinds(nodelink.AgentRewound{Done: true, Removed: 4})

	if look := b.lookAtRewind(id, second); look.Rewound || look.Obstacle != "" || look.Messages != 4 {
		t.Fatalf("the look gives %+v", look)
	}
	b.wantState(id, stateFailed)
	for range 2 {
		if done := b.rewind(id, second); !done.Rewound {
			t.Fatalf("going back gives %+v", done)
		}
	}
	if len(*calls) != 2 {
		t.Fatalf("the computer was asked %d times", len(*calls))
	}
	want := nodelink.AgentRewindAsk{SessionID: id, Provider: "claude", Conversation: "token", Directory: "/work/app", Do: true}
	if got := (*calls)[1]; !slices.Equal(got.Messages, []string{"e", "d", "c", "b"}) || got.Conversation != want.Conversation || got.Directory != want.Directory || !got.Do || got.Files != nil {
		t.Fatalf("the computer was asked for %+v", got)
	}
	session := b.wantState(id, stateIdle)
	if session.Failure != "" || session.EndedAt != nil || !slices.Equal(session.Rewound, []AgentRewoundPart{{From: second, Through: session.LastSequence}}) {
		t.Fatalf("the session is %+v", session)
	}
	if !slices.Contains(b.fixture.Push.Withdrawn(), "session:"+id) {
		t.Error("the notification about the forgotten answer stays")
	}
	if point := b.forkPoint(id, b.sequenceOf(id, "banana")); point.Obstacle != forkUnknown {
		t.Errorf("a forgotten answer gives %+v", point)
	}
	if left := outline(b.events(id)); !slices.Contains(left, "message cherry") {
		t.Errorf("what was forgotten cannot be read: %q", left)
	}

	b.node.sendErr = nodelink.Errorf(nodelink.CodeNotFound, "the agent does not run")
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/messages", map[string]any{"text": "another way"}).Code, http.StatusAccepted)
	started := b.node.started[len(b.node.started)-1]
	if !started.Rewound || started.ResumeToken != "token" || started.Prompt != "another way" {
		t.Fatalf("the computer starts %+v", started)
	}
	next := func(number int64, event nodelink.AgentEvent) nodelink.AgentEvent {
		event.Number, event.Run = number, started.Run
		return event
	}
	b.deliver(id, next(17, wrote(0, "another way", "f", true)), next(18, state(0, 0, stateWorking)), next(19, said(0, "pear")), next(20, state(0, 0, stateIdle)))
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/stop", map[string]any{}).Code, http.StatusAccepted)
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/messages", map[string]any{"text": "go on"}).Code, http.StatusAccepted)
	if started := b.node.started[len(b.node.started)-1]; started.Rewound {
		t.Error("the agent hears of the rewind a second time")
	}
}

func TestNothingIsPassedOnThatTheAgentForgot(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.threeMessages()
	first := b.sequenceOf(id, "fix the private bug")
	b.rewinds(nodelink.AgentRewound{Done: true, Removed: 4})
	if done := b.rewind(id, first); !done.Rewound {
		t.Fatalf("going back gives %+v", done)
	}
	b.deliver(id, wrote(14, "write a test", "e", true), state(15, 1, stateWorking), said(16, "pear"), wrote(17, "and docs", "f", true), said(18, "plum"), state(19, 1, stateIdle))
	session, err := b.service.find(t.Context(), uuid.MustParse(id))
	if err != nil {
		t.Fatal(err)
	}
	work, err := b.service.earlierWork(t.Context(), session, session)
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Join(work, "\n")
	for _, gone := range []string{"fix the private bug", "second", "steered", "third", "apple", "cherry"} {
		if strings.Contains(text, gone) {
			t.Errorf("the next agent hears of %q in %s", gone, text)
		}
	}
	for _, left := range []string{"asked for first\n\nwrite a test", "and docs", "pear", "plum"} {
		if strings.Count(text, left) != 1 {
			t.Errorf("the next agent does not hear %q once in %s", left, text)
		}
	}
}

func TestWhatKeepsASessionFromGoingBack(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.threeMessages()
	third := b.sequenceOf(id, "third")
	b.answerWith(nodelink.MethodAgentRewind, nil, nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown method"))
	response := b.phone.Get(fmt.Sprintf("/agent-sessions/%s/rewinds/%d", id, third))
	coretest.WantStatus(t, response.Code, http.StatusConflict)
	if problem := coretest.Decode[huma.ErrorModel](t, response.Body.Bytes()); problem.Type != "urn:tsynapse:"+olderNode {
		t.Fatalf("an older computer gives %+v", problem)
	}
	for told, want := range map[string]string{nodelink.RewindObstacleShortened: nodelink.RewindObstacleShortened, "a new reason": rewindUnknown} {
		b.rewinds(nodelink.AgentRewound{Obstacle: told})
		if done := b.rewind(id, third); done.Rewound || done.Obstacle != want {
			t.Errorf("%s: going back gives %+v", told, done)
		}
	}
	if session := b.session(id); len(session.Rewound) != 0 {
		t.Fatalf("the session forgot %+v", session.Rewound)
	}
	calls := b.rewinds(nodelink.AgentRewound{Done: true, Removed: 1})
	b.deliver(id, wrote(14, "work", "e", true), state(15, 1, stateWorking))
	for range 2 {
		if done := b.rewind(id, third); done.Obstacle != nodelink.ObstacleAtWork {
			t.Errorf("while the agent works going back gives %+v", done)
		}
		runs := int64(1)
		b.deliver(id, nodelink.AgentEvent{Number: 16, Run: 1, Kind: kindState, State: stateIdle, Background: &runs})
	}
	if len(*calls) != 0 {
		t.Errorf("the computer was asked for %+v", *calls)
	}
}

func TestAnAgentThatWentBackOnlyAPartForgetsOnlyThat(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.threeMessages()
	b.rewinds(nodelink.AgentRewound{Obstacle: nodelink.ObstacleOnlyPart, Removed: 1})
	if done := b.rewind(id, b.sequenceOf(id, "second")); done.Rewound || done.Obstacle != nodelink.ObstacleOnlyPart {
		t.Fatalf("going back gives %+v", done)
	}
	session := b.session(id)
	if !slices.Equal(session.Rewound, []AgentRewoundPart{{From: b.sequenceOf(id, "third"), Through: session.LastSequence}}) {
		t.Fatalf("the session forgot %+v", session.Rewound)
	}
	b.rewinds(nodelink.AgentRewound{Done: true, Removed: 2})
	b.rewind(id, b.sequenceOf(id, "second"))
	if session := b.session(id); !slices.Equal(session.Rewound, []AgentRewoundPart{{From: b.sequenceOf(id, "second"), Through: session.LastSequence}}) {
		t.Fatalf("the session forgot %+v", session.Rewound)
	}
}
