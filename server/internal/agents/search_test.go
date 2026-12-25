package agents

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) search(text string) []AgentSearchHit {
	b.t.Helper()
	response := b.phone.Get("/agent-search?search=" + url.QueryEscape(text))
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[core.Page[AgentSearchHit]](b.t, response.Body.Bytes()).Items
}

func (b *bench) startNamed(title, nodeID, directory string) string {
	b.t.Helper()
	response := b.laptop.Post("/agent-sessions", map[string]any{
		"prompt": "look at it", "title": title,
		"targets": []map[string]any{{"nodeId": nodeID, "provider": "claude", "directory": directory}},
	})
	coretest.WantStatus(b.t, response.Code, http.StatusCreated)
	b.clock.advance(time.Minute)
	return coretest.Decode[AgentSessionList](b.t, response.Body.Bytes()).Items[0].ID
}

func found(hits []AgentSearchHit) []string {
	ids := make([]string, 0, len(hits))
	for _, hit := range hits {
		ids = append(ids, hit.Session.ID)
	}
	return ids
}

func TestSessionsAreFoundByTheirTitleFolderAndComputer(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.fixture.Devices.Items = []core.Device{
		{ID: workshop, Name: "workshop.example.ts.net", OwnName: "Big Mac"},
		{ID: attic, Name: "attic.example.ts.net"},
	}
	shop := b.startNamed("Repair the Өдөр page", workshop, "/work/Shop_front")
	blog := b.startNamed("New colours", attic, "/work/blog")

	for text, want := range map[string][]string{
		"REPAIR":         {shop},
		"өдөр":           {shop},
		"shop_":          {shop},
		"big mac":        {shop},
		"attic colours":  {blog},
		"work":           {blog, shop},
		"attic repair":   {},
		"w_rk":           {},
		"100%":           {},
		`\`:              {},
		"colours page":   {},
		"  New  colours": {blog},
	} {
		hits := b.search(text)
		if got := found(hits); !slices.Equal(got, want) {
			t.Errorf("%q found %v, want %v", text, got, want)
		}
		for _, hit := range hits {
			if hit.Excerpt != nil {
				t.Errorf("%q gave the excerpt %+v", text, hit.Excerpt)
			}
		}
	}
}

func TestSessionsAreFoundByWhatWasSaidWithTheTextAroundIt(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startNamed("Shop", workshop, "/work/shop")
	long := strings.Repeat("before it ", 20) + "the\n\nReconnect   Loop is gone" + strings.Repeat(" and after", 40)
	b.deliver(id,
		state(1, 1, stateWorking),
		said(2, "A reconnect loop?"),
		said(3, long),
		nodelink.AgentEvent{Number: 4, Run: 1, Kind: "tool", Tool: "Bash", Detail: "grep hidden"},
		nodelink.AgentEvent{Number: 5, Run: 1, Kind: "result", Tool: "Bash", Text: "hidden output"},
	)

	hits := b.search("reconnect loop")
	if len(hits) != 1 || hits[0].Excerpt == nil {
		t.Fatalf("found %+v", hits)
	}
	excerpt := *hits[0].Excerpt
	events := b.events(id)
	if said := events[excerpt.Sequence-1]; said.Text != long || excerpt.Kind != "message" {
		t.Errorf("the excerpt %+v belongs to %+v", excerpt, said)
	}
	if excerpt.Match != "Reconnect Loop" {
		t.Errorf("the match is %q", excerpt.Match)
	}
	if want := "…it before it before it before it the "; excerpt.Before != want {
		t.Errorf("before it stands %q, want %q", excerpt.Before, want)
	}
	if !strings.HasPrefix(excerpt.After, " is gone and after") || !strings.HasSuffix(excerpt.After, "…") || len([]rune(excerpt.After)) > excerptAfter {
		t.Errorf("after it stands %q", excerpt.After)
	}
	if hits := b.search("shop reconnect"); len(hits) != 1 || hits[0].Excerpt == nil || hits[0].Excerpt.Match != "Reconnect" {
		t.Errorf("a word of the title and one of a message found %+v", hits)
	}
	if hits := b.search("hidden"); len(hits) != 0 {
		t.Errorf("the output of a tool was found: %+v", hits)
	}
}

func TestTheFirstPromptIsFoundHoweverOldTheSessionIs(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.finishOne()
	b.clock.advance(100 * day)
	b.forget()
	hits := b.search("private bug")
	if got := found(hits); !slices.Equal(got, []string{id}) {
		t.Fatalf("found %v", got)
	}
	if excerpt := *hits[0].Excerpt; excerpt != (AgentExcerpt{Kind: kindPrompt, Before: "fix the ", Match: "private bug"}) {
		t.Errorf("the excerpt is %+v", excerpt)
	}
}

func TestTheSearchComesInPagesAndRefusesNothingButBlanks(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	first := b.startNamed("a", workshop, "/work/a")
	second := b.startNamed("b", workshop, "/work/b")
	third := b.startNamed("c", workshop, "/work/c")
	idOf := func(hit AgentSearchHit) string { return hit.Session.ID }
	if got := inPages(b, "/agent-search?search=work&limit=1", idOf); !slices.Equal(got, []string{third, second, first}) {
		t.Errorf("listed %v", got)
	}
	coretest.WantStatus(t, b.phone.Get("/agent-search?search=%20%20").Code, http.StatusUnprocessableEntity)
	coretest.WantStatus(t, b.phone.Get("/agent-search").Code, http.StatusUnprocessableEntity)
}
