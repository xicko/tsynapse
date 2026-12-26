package agents

import (
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) toldOfSessions(act func()) []events.AgentSessionData {
	b.t.Helper()
	before := len(b.fixture.Events.Data())
	act()
	var told []events.AgentSessionData
	for _, data := range b.fixture.Events.Data()[before:] {
		if session, isSession := data.(events.AgentSessionData); isSession {
			told = append(told, session)
		}
	}
	return told
}

func TestAnEventCarriesTheNumbersWhenNothingElseOfTheSessionChanged(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.connected(workshop)
	disk := b.countsTokens()
	id := b.startOne().ID
	room := &nodelink.AgentRoom{Used: 50_000, Size: 200_000}

	told := b.toldOfSessions(func() { b.deliver(id, state(1, 1, stateWorking)) })
	if len(told) != 1 || told[0] != (events.AgentSessionData{SessionID: id}) {
		t.Fatalf("a new state is told as %+v", told)
	}
	told = b.toldOfSessions(func() { b.deliver(id, nodelink.AgentEvent{Number: 2, Run: 1, Kind: "state", Room: room}) })
	session := b.session(id)
	want := events.AgentSessionNumbers{LastSequence: session.LastSequence, UpdatedAt: &session.UpdatedAt, Room: &events.AgentSessionRoom{Used: 50_000, Size: 200_000}}
	if len(told) != 1 || told[0].Numbers == nil || !told[0].Numbers.UpdatedAt.Equal(session.UpdatedAt) {
		t.Fatalf("more use of the room is told as %+v", told)
	}
	want.UpdatedAt = told[0].Numbers.UpdatedAt
	if !reflect.DeepEqual(*told[0].Numbers, want) {
		t.Fatalf("the numbers are %+v, want %+v", *told[0].Numbers, want)
	}
	room.Used = 60_000
	told = b.toldOfSessions(func() {
		b.deliver(id, nodelink.AgentEvent{Number: 3, Run: 1, Kind: "state", State: stateIdle, Room: room})
	})
	if len(told) != 1 || told[0].Numbers != nil {
		t.Fatalf("a new state with more use of the room is told as %+v", told)
	}

	disk.spans[id] = []nodelink.AgentTokensInSpan{spent(b.clock.read().Add(-time.Hour), 5)}
	told = b.toldOfSessions(func() { b.countTokens(disk, workshop) })
	used := events.AgentSessionTokens(*b.session(id).Tokens)
	if len(told) != 1 || !reflect.DeepEqual(told[0], events.AgentSessionData{SessionID: id, Numbers: &events.AgentSessionNumbers{Tokens: &used}}) {
		t.Fatalf("counted tokens are told as %+v", told)
	}
	b.clock.advance(time.Minute)
	if told = b.toldOfSessions(func() { b.countTokens(disk, workshop) }); told != nil {
		t.Fatalf("the same count is told again: %+v", told)
	}
}

func TestAListHasTheBeginningOfAPromptAndTheSessionAllOfIt(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.connected(workshop)
	prompt := strings.Repeat("Look at the cart. ", 100)
	id := b.startWith(prompt).ID
	listed := coretest.Decode[core.Page[AgentSession]](t, b.phone.Get("/agent-sessions").Body.Bytes()).Items[0].Prompt
	if whole := b.session(id).Prompt; whole != prompt {
		t.Fatalf("the session has %d characters of its prompt, want %d", len(whole), len(prompt))
	}
	begin, isCut := strings.CutSuffix(listed, "…")
	if !isCut || !strings.HasPrefix(prompt, begin) || len(begin) != listedPrompt-1 {
		t.Fatalf("the list has %q", listed)
	}
	if manager := b.projects()[0].Manager; manager == nil || manager.Prompt != listed {
		t.Fatalf("the list of projects has the manager %+v", manager)
	}
}

func TestOneQuestionFindsEverySessionAtWork(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.connected(workshop)
	idle, starting, working := b.startOne().ID, b.startOne().ID, b.startOne().ID
	b.deliver(idle, state(1, 1, stateIdle))
	b.deliver(working, state(1, 1, stateWorking))
	for _, order := range []string{"started", "updated"} {
		query := url.Values{"state": {"at_work"}, "order": {order}}
		page := coretest.Decode[core.Page[AgentSession]](t, b.phone.Get("/agent-sessions?"+query.Encode()).Body.Bytes())
		found := map[string]bool{}
		for _, session := range page.Items {
			found[session.ID] = true
		}
		if want := map[string]bool{starting: true, working: true}; !reflect.DeepEqual(found, want) {
			t.Fatalf("at work, %s first: %v, want %v", order, found, want)
		}
	}
}
