package agents

import (
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const nextMessage = "Run the tests"

func suggests(number, run int64, text string) nodelink.AgentEvent {
	return nodelink.AgentEvent{Number: number, Run: run, Kind: "state", SuggestedMessage: text}
}

func (b *bench) wantSuggested(id, want string) {
	b.t.Helper()
	if told := b.session(id).SuggestedMessage; told != want {
		b.t.Fatalf("the session suggests %q, want %q", told, want)
	}
}

func TestASuggestedMessageLastsUntilTheNextTurn(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.fixture.Settings.Values.AgentsSuggestMessages = true
	id := b.idle()
	before, pushed := b.session(id), b.pushed()
	b.deliver(id, suggests(3, 1, nextMessage))
	b.wantSuggested(id, nextMessage)
	if after := b.session(id); after.LastSequence != before.LastSequence || !slices.Equal(b.pushed(), pushed) {
		t.Fatalf("a suggestion is in the timeline or rang: %+v, %q", after, b.pushed())
	}
	var page core.Page[AgentSession]
	listed := b.phone.Get("/agent-sessions")
	coretest.WantStatus(t, listed.Code, http.StatusOK)
	if page = coretest.Decode[core.Page[AgentSession]](t, listed.Body.Bytes()); len(page.Items) != 1 || page.Items[0].SuggestedMessage != "" {
		t.Fatalf("the list shows %+v", page.Items)
	}
	b.deliver(id, state(4, 1, stateWorking))
	b.wantSuggested(id, "")
	b.deliver(id, suggests(5, 1, "Too late"))
	b.wantSuggested(id, "")
	room := nodelink.AgentEvent{Number: 8, Run: 1, Kind: "state", Room: &nodelink.AgentRoom{Used: 1, Size: 2}}
	b.deliver(id, state(6, 1, stateIdle), suggests(7, 1, "Commit this"), room)
	b.wantSuggested(id, "Commit this")
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/stop").Code, http.StatusAccepted)
	b.wantSuggested(id, "")
}

func TestOnlyACleanLineOfThisRunIsSuggested(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.idle()
	b.deliver(id, suggests(3, 1, nextMessage))
	b.wantSuggested(id, "")
	b.fixture.Settings.Values.AgentsSuggestMessages = true
	b.deliver(id, suggests(4, 2, nextMessage), suggests(5, 1, "two\nlines"), suggests(6, 1, strings.Repeat("a", suggestionLimit+1)))
	b.wantSuggested(id, "")
}

func TestOnlyWhatTheOwnerReadsIsAskedToSuggest(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.startOne()
	if b.wantStarts(1).Suggests {
		t.Fatal("an agent suggests before the owner turned it on")
	}
	b.fixture.Settings.Values.AgentsSuggestMessages = true
	b.startOne()
	if !b.wantStarts(2).Suggests {
		t.Fatal("an agent does not suggest although the owner wants it")
	}
	session := b.startOne()
	row, err := b.service.queries.GetAgentSession(t.Context(), uuid.MustParse(session.ID))
	if err != nil {
		t.Fatal(err)
	}
	if isReadByOwner(row, nodelink.CrewWorker) || !isReadByOwner(row, nodelink.CrewManager) {
		t.Fatal("a worker suggests, or a manager does not")
	}
	row.OpinionOf = &row.ID
	if isReadByOwner(row, nodelink.CrewNone) {
		t.Fatal("a second opinion suggests")
	}
}

func TestTurningSuggestionsOffForgetsThemAndTellsRunningAgents(t *testing.T) {
	t.Parallel()
	b := newCrewBench(t)
	var mutex sync.Mutex
	told := []bool{}
	b.fixture.Nodes.Handlers[nodelink.MethodAgentCrewRole] = func(_ string, parameters any) (any, error) {
		role, _ := parameters.(nodelink.AgentCrewRole)
		mutex.Lock()
		defer mutex.Unlock()
		told = append(told, role.Suggests)
		return nil, nil
	}
	turn := func(on bool) {
		t.Helper()
		b.fixture.Settings.Values.AgentsSuggestMessages = on
		b.service.SuggestionsTurned(t.Context(), on)
		if err := b.service.tellRoles(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	b.fixture.Settings.Values.AgentsSuggestMessages = true
	b.startAt(workshop, shopFolder)
	b.rests()
	id := b.manager.ID
	b.deliver(id, suggests(3, 1, nextMessage))
	b.wantSuggested(id, nextMessage)
	before := len(b.fixture.Events.Data())
	turn(false)
	b.wantSuggested(id, "")
	announced := []string{}
	for _, data := range b.fixture.Events.Data()[before:] {
		if session, isSession := data.(events.AgentSessionData); isSession {
			announced = append(announced, session.SessionID)
		}
	}
	if !slices.Equal(announced, []string{id}) {
		t.Fatalf("announced %q, want only %s", announced, id)
	}
	turn(false)
	turn(true)
	b.wantSuggested(id, "")
	if !slices.Equal(told, []bool{false, true, true}) {
		t.Fatalf("an agent that suggests and one that began without were told %v", told)
	}
}
