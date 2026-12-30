package agents

import (
	"net/http"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func calls(number int64, title string) nodelink.AgentEvent {
	return nodelink.AgentEvent{Number: number, Run: 1, Kind: "state", SuggestedTitle: title}
}

func TestTheNameThatAnAgentFoundStaysBesideTheTitle(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.idle()
	before := b.session(id)
	b.deliver(id, calls(3, "Repair of the pump"), calls(4, "two\nlines"), calls(5, strings.Repeat("a", suggestedTitleLimit+1)))
	after := b.session(id)
	if after.SuggestedTitle != "Repair of the pump" || after.Title != before.Title || after.LastSequence != before.LastSequence {
		t.Fatalf("after the name: %+v", after)
	}
	listed := b.phone.Get("/agent-sessions")
	coretest.WantStatus(t, listed.Code, http.StatusOK)
	if page := coretest.Decode[core.Page[AgentSession]](t, listed.Body.Bytes()); page.Items[0].SuggestedTitle != "Repair of the pump" {
		t.Fatalf("the list shows %+v", page.Items)
	}
}

func TestOnlyASessionWithoutANameAsksForOne(t *testing.T) {
	t.Parallel()
	usual := store.AgentSession{Provider: "claude", Directory: "/home/me/shop", Title: "claude in shop"}
	for name, test := range map[string]struct {
		change func(session *store.AgentSession)
		role   string
		want   bool
	}{
		"nobody named it":      {func(*store.AgentSession) {}, nodelink.CrewNone, true},
		"the owner named it":   {func(s *store.AgentSession) { s.Title, s.TitleBy = "Pump", titleByPerson }, nodelink.CrewNone, false},
		"it was named at once": {func(s *store.AgentSession) { s.Title = "Pump" }, nodelink.CrewNone, false},
		"it has one already":   {func(s *store.AgentSession) { s.SuggestedTitle = "Pump" }, nodelink.CrewNone, false},
		"a question":           {func(s *store.AgentSession) { s.IsQuestion = true }, nodelink.CrewNone, false},
		"a worker":             {func(*store.AgentSession) {}, nodelink.CrewWorker, false},
	} {
		session := usual
		test.change(&session)
		if wantsTitle(session, test.role) != test.want {
			t.Errorf("%s: want %t", name, test.want)
		}
	}
}
