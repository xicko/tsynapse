package agents

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
)

func (b *bench) organize(id string, change map[string]any) AgentSession {
	b.t.Helper()
	response := b.phone.Patch("/agent-sessions/"+id, change)
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[AgentSession](b.t, response.Body.Bytes())
}

func (b *bench) listed(query string) []string {
	b.t.Helper()
	return inPages(b, "/agent-sessions?limit=2"+query, idOfSession)
}

func TestTheNameOfTheOwnerStaysUntilItIsTakenAway(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	b.fixture.Events.Published()
	if renamed := b.organize(id, map[string]any{"title": "  Fix\nthe cart  "}); renamed.Title != "Fix the cart" {
		t.Fatalf("the title is %q", renamed.Title)
	}
	if !slices.Contains(b.fixture.Events.Published(), events.AgentSessionUpdated) {
		t.Fatal("the new name was not published")
	}
	b.deliver(id, state(1, 1, stateWorking), said(2, "one"), state(3, 1, stateIdle))
	if session := b.session(id); session.Title != "Fix the cart" {
		t.Fatalf("after a turn the title is %q", session.Title)
	}
	if session := b.organize(id, map[string]any{"title": " "}); session.Title != "claude in app" {
		t.Fatalf("without a name the title is %q", session.Title)
	}
	coretest.WantStatus(t, b.phone.Patch("/agent-sessions/01999999-0000-7000-8000-000000000003", map[string]any{"title": "x"}).Code, http.StatusNotFound)
}

func TestPinnedSessionsComeFirstOverAllPages(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	var ids []string
	for range 5 {
		ids = append(ids, b.finishOne())
		b.clock.advance(time.Minute)
	}
	b.organize(ids[0], map[string]any{"pinned": true})
	b.organize(ids[2], map[string]any{"pinned": true})
	want := []string{ids[2], ids[0], ids[4], ids[3], ids[1]}
	if got := b.listed("&order=updated"); !slices.Equal(got, want) {
		t.Errorf("listed %v, want %v", got, want)
	}
	if session := b.organize(ids[0], map[string]any{"pinned": false}); session.Pinned {
		t.Error("the session is still pinned")
	}
}

func TestAnArchivedSessionLeavesTheListAndIsStillFound(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	stays := b.finishOne()
	goes := b.finishOne()
	b.organize(goes, map[string]any{"pinned": true})
	if session := b.organize(goes, map[string]any{"archived": true}); !session.Archived || session.Pinned || session.Kept {
		t.Fatalf("the archived session is %+v", session)
	}
	for _, order := range []string{"started", "updated"} {
		if got := b.listed("&order=" + order); !slices.Equal(got, []string{stays}) {
			t.Errorf("the list by %s has %v", order, got)
		}
		if got := b.listed("&archived=true&order=" + order); !slices.Equal(got, []string{goes}) {
			t.Errorf("the archive by %s has %v", order, got)
		}
	}
	if got := found(b.search("private bug")); !slices.Contains(got, goes) {
		t.Errorf("the search found %v", got)
	}
	if session := b.organize(goes, map[string]any{"pinned": true}); session.Archived || !session.Pinned {
		t.Errorf("the pinned session is %+v", session)
	}
}

func TestASessionThatWorksIsNeverInTheArchive(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	b.deliver(id, state(1, 1, stateWorking))
	coretest.WantStatus(t, b.phone.Patch("/agent-sessions/"+id, map[string]any{"archived": true}).Code, http.StatusConflict)
	b.deliver(id, state(2, 1, stateIdle))
	b.organize(id, map[string]any{"archived": true})
	b.deliver(id, said(3, "a late word"))
	if !b.session(id).Archived {
		t.Error("a late message took the session out of the archive")
	}
	b.deliver(id, state(4, 1, stateWorking))
	if b.session(id).Archived {
		t.Error("the session works in the archive")
	}
}

func TestASessionIsPinnedOrArchivedButNotBoth(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.finishOne()
	coretest.WantStatus(t, b.phone.Patch("/agent-sessions/"+id, map[string]any{"pinned": true, "archived": true}).Code, http.StatusUnprocessableEntity)
	if session := b.organize(id, map[string]any{}); session.Pinned || session.Archived {
		t.Errorf("an empty change gave %+v", session)
	}
}
