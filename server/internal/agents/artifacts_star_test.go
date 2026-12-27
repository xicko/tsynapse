package agents

import (
	"net/http"
	"net/url"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) library(query url.Values) core.Page[AgentArtifact] {
	b.t.Helper()
	response := b.phone.Get("/agent-artifacts?" + query.Encode())
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[core.Page[AgentArtifact]](b.t, response.Body.Bytes())
}

func (b *bench) wantLibrary(query url.Values, want ...string) []AgentArtifact {
	b.t.Helper()
	items := b.library(query).Items
	titles := make([]string, 0, len(items))
	for _, one := range items {
		titles = append(titles, one.Title)
	}
	if !slices.Equal(titles, want) {
		b.t.Fatalf("%s lists %q, want %q", query.Encode(), titles, want)
	}
	return items
}

func (b *bench) stars(artifactID string, starred bool) AgentArtifact {
	b.t.Helper()
	response := b.phone.Patch("/agent-artifacts/"+artifactID, map[string]any{"starred": starred})
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	changed := coretest.Decode[AgentArtifact](b.t, response.Body.Bytes())
	if changed.Starred != starred {
		b.t.Fatalf("after the change it is %+v", changed)
	}
	return changed
}

func (b *bench) forgetAll() {
	b.t.Helper()
	b.forget()
	if err := b.service.forgetUnused(b.t.Context()); err != nil {
		b.t.Fatal(err)
	}
}

func TestOneListHasEverythingThatAgentsLeft(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	shop, other := b.startAt(workshop, "/work/shop"), b.startAt(workshop, "/work/other")
	b.deliver(shop.ID, state(1, 1, stateWorking), naming(2, named("/work/shop/docs/Übersicht.md", "How the cart works", "a"), named("/work/shop/old.html", "Shelves", "b")))
	b.deliver(other.ID, state(1, 1, stateWorking))
	b.showsPicture(other, nodelink.AgentPictureShown{Text: "The cart in the dark", AttachmentID: b.sentBy(workshop, pictureOf(t, 2, 2))})
	all := b.wantLibrary(url.Values{"show": {"all"}}, "The cart in the dark", "Shelves", "How the cart works")
	b.reviews(map[string]any{"ids": []string{all[1].ID}})
	b.stars(all[1].ID, true)
	b.ends(shop.ID)
	coretest.WantStatus(t, b.phone.Patch("/agent-sessions/"+shop.ID, map[string]any{"archived": true, "title": "The shop"}).Code, http.StatusOK)

	projectID := b.session(shop.ID).ProjectID
	b.wantLibrary(url.Values{}, "The cart in the dark")
	b.wantLibrary(url.Values{"show": {"starred"}}, "Shelves")
	b.wantLibrary(url.Values{"show": {"all"}, "search": {" CART "}}, "The cart in the dark", "How the cart works")
	b.wantLibrary(url.Values{"show": {"all"}, "search": {"u\u0308BERSICHT.md"}}, "How the cart works")
	b.wantLibrary(url.Values{"show": {"all"}, "search": {"docs"}})
	b.wantLibrary(url.Values{"show": {"all"}, "search": {"%"}})
	b.wantLibrary(url.Values{"show": {"all"}, "kind": {"document"}}, "How the cart works")
	b.wantLibrary(url.Values{"show": {"all"}, "kind": {"picture"}, "projectId": {projectID}})
	inShop := b.wantLibrary(url.Values{"show": {"all"}, "projectId": {projectID}}, "Shelves", "How the cart works")
	if inShop[0].SessionTitle != "The shop" || !inShop[0].Starred || inShop[1].Starred {
		t.Fatalf("the library shows %+v", inShop)
	}
	first := b.library(url.Values{"show": {"all"}, "limit": {"2"}})
	b.wantLibrary(url.Values{"show": {"all"}, "limit": {"2"}, "cursor": {first.NextCursor}}, "How the cart works")
	coretest.WantStatus(t, b.phone.Get("/agent-artifacts?show=some").Code, http.StatusUnprocessableEntity)
}

func TestWhatHasAStarStaysWhenTheOutputGoes(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	session := b.startOne()
	page, plain := b.sentBy(workshop, []byte(planPage)), b.sentBy(workshop, []byte("<title>Plain</title>"))
	picture := b.sentBy(workshop, pictureOf(t, 2, 2))
	b.deliver(session.ID, state(1, 1, stateWorking))
	b.shows(workshop, session, nodelink.AgentPageShown{AttachmentID: page})
	b.shows(workshop, session, nodelink.AgentPageShown{AttachmentID: plain})
	b.showsPicture(session, nodelink.AgentPictureShown{Text: "The page now", AttachmentID: picture})
	b.deliver(session.ID, naming(2, named(notesPath, "My notes", "# My notes")), state(3, 1, stateIdle))
	left := b.wantLeft(session.ID, "document My notes new", "picture The page now new", "page Plain new", "page The plan new")
	b.answerWith(nodelink.MethodAgentPage, nodelink.AgentPageFound{AttachmentID: b.sentBy(workshop, []byte("# My notes")), Path: notesPath}, nil)
	notes := b.stars(left[0].ID, true).ContentID
	if notes == "" {
		t.Fatal("the document with a star is not on the hub")
	}
	b.stars(left[1].ID, true)
	b.stars(left[3].ID, true)
	if counted := b.session(session.ID).Artifacts; counted.Starred != 3 {
		t.Fatalf("the session counts %+v", counted)
	}

	b.clock.advance(91 * day)
	b.forgetAll()
	kept := b.wantLeft(session.ID, "document My notes new", "picture The page now new", "page The plan new")
	if kept[0].Sequence != 0 || kept[0].ContentID != notes || len(b.keptEvents(session.ID)) != 0 {
		t.Fatalf("after the output went the hub has %+v", kept)
	}
	for id, isKept := range map[string]bool{page: true, picture: true, notes: true, plain: false} {
		b.wantStored(id, isKept)
	}
	b.answerWith(nodelink.MethodAgentPage, nil, nodelink.Errorf(nodelink.CodeNotFound, "this page is no longer on the computer"))
	if opened := b.opens(session.ID, notesPath, http.StatusOK); opened.ID != notes || !opened.Kept {
		t.Fatalf("the document with a star opens as %+v", opened)
	}
	told := len(b.fixture.Events.Published())
	b.clock.advance(2 * summaryKeptFor)
	b.forgetAll()
	if again := b.fixture.Events.Published()[told:]; len(again) != 0 {
		t.Fatalf("a session with nothing to remove was announced again: %v", again)
	}
	b.wantLeft(session.ID, "document My notes new", "picture The page now new", "page The plan new")

	for _, one := range kept[:2] {
		b.stars(one.ID, false)
	}
	b.forgetAll()
	b.wantLeft(session.ID, "page The plan new")
	b.wantStored(notes, false)
	b.stars(kept[2].ID, false)
	b.forgetAll()
	coretest.WantStatus(t, b.phone.Get("/agent-sessions/"+session.ID).Code, http.StatusNotFound)
	b.wantStored(page, false)
}

func TestAStarStaysWithTheNextVersion(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	session := b.startOne()
	b.deliver(session.ID, state(1, 1, stateWorking), naming(2, named(notesPath, "The plan", "first")))
	first := b.wantLeft(session.ID, "document The plan new")[0]
	b.answerWith(nodelink.MethodAgentPage, nil, nodelink.ErrDisconnected)
	if starred := b.stars(first.ID, true); starred.ContentID != "" {
		t.Fatalf("a computer that is away gave %+v", starred)
	}
	b.answerWith(nodelink.MethodAgentPage, nodelink.AgentPageFound{AttachmentID: b.sentBy(workshop, []byte("first")), Path: notesPath}, nil)
	content := b.opens(session.ID, notesPath, http.StatusOK).ID
	b.deliver(session.ID, naming(3, named(notesPath, "The plan, shorter", "second")), state(4, 1, stateIdle))
	second := b.wantLeft(session.ID, "document The plan, shorter new")[0]
	if !second.Starred || second.ID == first.ID || second.ContentID != content {
		t.Fatalf("the next version is %+v", second)
	}
	for _, unknown := range []string{first.ID, uuid.NewString()} {
		coretest.WantStatus(t, b.phone.Patch("/agent-artifacts/"+unknown, map[string]any{"starred": true}).Code, http.StatusNotFound)
	}
	b.reviews(map[string]any{"contentIds": []string{content}})
	b.wantLeft(session.ID, "document The plan, shorter new")
	b.clock.advance(91*day + time.Hour)
	b.forgetAll()
	b.wantStored(content, true)
}

func TestWhatOnlyAStarKeepsIsNotReplaced(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	session := b.startOne()
	b.deliver(session.ID, state(1, 1, stateWorking), naming(2, named(notesPath, "The plan", "first")), state(3, 1, stateIdle))
	b.answerWith(nodelink.MethodAgentPage, nodelink.AgentPageFound{AttachmentID: b.sentBy(workshop, []byte("first")), Path: notesPath}, nil)
	starred := b.stars(b.left(session.ID)[0].ID, true)
	if starred.OnlyStar {
		t.Fatalf("with the output still there it is %+v", starred)
	}
	b.clock.advance(91 * day)
	b.forgetAll()
	b.answerWith(nodelink.MethodAgentPage, nodelink.AgentPageFound{AttachmentID: b.sentBy(workshop, []byte("another file")), Path: notesPath}, nil)
	if opened := b.opens(session.ID, notesPath, http.StatusOK); opened.ID != starred.ContentID || !opened.Kept {
		t.Fatalf("it opens as %+v", opened)
	}
	b.wantStored(starred.ContentID, true)
	if kept := b.wantLibrary(url.Values{"show": {"starred"}}, "The plan")[0]; !kept.OnlyStar || !b.left(session.ID)[0].OnlyStar {
		t.Fatalf("after the output went it is %+v", kept)
	}
}

func TestAnotherPageWithTheSameTitleTakesNoStar(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	session := b.startOne()
	b.deliver(session.ID, state(1, 1, stateWorking))
	first, second := b.sentBy(workshop, []byte("<title>Report</title>1")), b.sentBy(workshop, []byte("<title>Report</title>2"))
	b.shows(workshop, session, nodelink.AgentPageShown{AttachmentID: first})
	b.stars(b.wantLeft(session.ID, "page Report new")[0].ID, true)
	b.shows(workshop, session, nodelink.AgentPageShown{AttachmentID: second})
	left := b.wantLeft(session.ID, "page Report new", "page Report new")
	if left[0].Starred || left[0].ContentID != second || !left[1].Starred || left[1].ContentID != first {
		t.Fatalf("the two pages are %+v", left)
	}
	b.shows(workshop, session, nodelink.AgentPageShown{AttachmentID: b.sentBy(workshop, []byte("<title>Report</title>3"))})
	b.wantLeft(session.ID, "page Report new", "page Report new")
	b.deliver(session.ID, state(2, 1, stateIdle))
	b.clock.advance(91 * day)
	b.forgetAll()
	b.wantLeft(session.ID, "page Report new")
	b.wantStored(first, true)
	b.wantStored(second, false)
}
