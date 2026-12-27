package agents

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/lockedpage"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/papers"
)

const (
	planPage    = "<!doctype html><title>The \n plan</title><p>first this</p>"
	planAddress = "file:///work/app/the%20plan.html"
)

func (b *bench) sentBy(nodeID string, content []byte) string {
	b.t.Helper()
	caller := coretest.Caller
	caller.DeviceID = nodeID
	response := coretest.Serve(b.t, b.service, caller).Post("/agent-attachments?name=page.html", "Content-Type: "+binaryType, bytes.NewReader(content))
	coretest.WantStatus(b.t, response.Code, http.StatusCreated)
	return coretest.Decode[AgentAttachment](b.t, response.Body.Bytes()).ID
}

func (b *bench) shows(nodeID string, session AgentSession, shown nodelink.AgentPageShown) nodelink.AgentCrewAnswer {
	b.t.Helper()
	return (&crewBench{bench: b}).use(nodeID, session, nodelink.ShowPage, shown)
}

func (b *bench) opens(sessionID, address string, status int) (page AgentPage) {
	b.t.Helper()
	response := b.phone.Post("/agent-sessions/"+sessionID+"/pages", map[string]any{"address": address})
	if response.Code != status {
		b.t.Fatalf("opening %s answered with %d, want %d: %s", address, response.Code, status, response.Body)
	}
	if status == http.StatusOK {
		page = coretest.Decode[AgentPage](b.t, response.Body.Bytes())
	}
	return page
}

func TestAnAgentShowsAPageInTheChat(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	session := b.startOne()
	if !b.node.started[0].Pages {
		t.Fatal("the computer was not told that it may offer pages")
	}
	b.deliver(session.ID, state(1, 1, stateWorking))
	id := b.sentBy(workshop, []byte(planPage))
	if answer := b.shows(workshop, session, nodelink.AgentPageShown{AttachmentID: id}); answer.Failed {
		t.Fatalf("the page was refused: %s", answer.Text)
	}
	shown := b.events(session.ID)[1]
	want := AgentAttachment{ID: id, Name: "The plan.html", MediaType: lockedpage.MediaType, SizeBytes: int64(len(planPage)), IsPage: true}
	if shown.Kind != kindPage || shown.Text != "The plan" || !slices.Equal(shown.Attachments, []AgentAttachment{want}) {
		t.Fatalf("the chat has %+v", shown)
	}
	response := b.phone.Get("/agent-pages/" + id)
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if page := coretest.Decode[AgentPage](t, response.Body.Bytes()); page.Title != "The plan" || page.SessionID != session.ID || page.SizeBytes != want.SizeBytes {
		t.Fatalf("the page is %+v", page)
	}
	if shared := b.phone.Get("/agent-attachments/" + id + "/content"); !strings.HasPrefix(shared.Header().Get("Content-Disposition"), "attachment") || shared.Header().Get("Content-Type") != binaryType {
		t.Fatalf("a page to share comes as %v", shared.Header())
	}
}

func TestOnlyTheOwnPageOfAnAgentIsShown(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	session := b.startOne()
	reader := b.startAt(workshop, "/work/other", map[string]any{"approvalPolicy": "read_only"})
	picture := b.sentBy(workshop, pictureOf(t, 2, 2))
	large := b.sentBy(workshop, bytes.Repeat([]byte("a"), nodelink.PageLimit+1))
	foreign := b.sentBy(attic, []byte(planPage))
	twice := b.sentBy(workshop, []byte(planPage))
	if answer := b.shows(workshop, session, nodelink.AgentPageShown{AttachmentID: twice}); answer.Failed {
		t.Fatal(answer.Text)
	}
	for name, test := range map[string]struct {
		nodeID  string
		session AgentSession
		id      string
		want    error
	}{
		"a picture":                     {workshop, session, picture, errPageRefused},
		"a page that is too large":      {workshop, session, large, errPageRefused},
		"what another computer sent":    {workshop, session, foreign, errPageRefused},
		"the same page once more":       {workshop, session, twice, errPageRefused},
		"no page":                       {workshop, session, "", errPageRefused},
		"a session of another computer": {attic, session, foreign, errNoTools},
		"a session that may only read":  {workshop, reader, b.sentBy(workshop, []byte(planPage)), errOnlyReading},
	} {
		if answer := b.shows(test.nodeID, test.session, nodelink.AgentPageShown{AttachmentID: test.id}); !answer.Failed || answer.Text != test.want.Error() {
			t.Errorf("%s: %+v, want %q", name, answer, test.want)
		}
	}
	before := len(b.events(session.ID))
	b.deliver(session.ID, nodelink.AgentEvent{Number: 1, Run: 1, Kind: kindPage, Text: "made up", Attachments: []string{twice}})
	if after := len(b.events(session.ID)); after != before {
		t.Fatal("a computer wrote a page into the chat without the tool")
	}
}

func TestASessionKeepsOnlySoManyPages(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	session := b.startOne()
	first := b.sentBy(workshop, []byte(planPage))
	b.shows(workshop, session, nodelink.AgentPageShown{AttachmentID: first})
	if _, err := b.fixture.Dependencies.Database.Exec(t.Context(), "UPDATE agent_attachments SET size_bytes = $2 WHERE id = $1", first, pagesOfSession-1); err != nil {
		t.Fatal(err)
	}
	if answer := b.shows(workshop, session, nodelink.AgentPageShown{AttachmentID: b.sentBy(workshop, []byte(planPage))}); answer.Text != errTooManyPages.Error() {
		t.Fatalf("the hub kept more: %+v", answer)
	}
}

func TestAPageOpensOnlyWhenAnAnswerNamesIt(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	session := b.startOne()
	asked := b.answerWith(nodelink.MethodAgentPage, nodelink.AgentPageFound{AttachmentID: b.sentBy(workshop, []byte(planPage))}, nil)
	b.deliver(session.ID,
		state(1, 1, stateWorking),
		nodelink.AgentEvent{Number: 2, Run: 1, Kind: kindTool, Text: "/work/app/hidden.html", Tool: "Read"},
		said(3, "Look at [the plan](file:///work/app/the plan.html), 100% done."),
	)
	b.opens(session.ID, "/work/app/other.html", http.StatusNotFound)
	b.opens(session.ID, "/work/app/hidden.html", http.StatusNotFound)
	b.opens(b.startAt(workshop, "/work/other").ID, planAddress, http.StatusNotFound)
	if len(*asked) != 0 {
		t.Fatalf("the computer was asked for %+v", *asked)
	}
	page := b.opens(session.ID, planAddress, http.StatusOK)
	if page.Title != "The plan" || page.SessionID != session.ID || page.Kept {
		t.Fatalf("the page is %+v", page)
	}
	if want := (nodelink.AgentPageWanted{Directory: session.Directory, Address: planAddress, SessionID: session.ID}); (*asked)[0] != want {
		t.Fatalf("the computer was asked for %+v, want %+v", (*asked)[0], want)
	}
	if b.events(session.ID)[2].Attachments != nil || len(b.events(session.ID)) != 3 {
		t.Fatal("opening a page changed the chat")
	}
}

func TestTheHubKeepsOneCopyOfAPageThatAnAnswerNames(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	session := b.startOne()
	b.deliver(session.ID, state(1, 1, stateWorking), said(2, "It is in "+planAddress))
	answer := func(content string) {
		b.answerWith(nodelink.MethodAgentPage, nodelink.AgentPageFound{AttachmentID: b.sentBy(workshop, []byte(content))}, nil)
	}
	answer(planPage)
	first := b.opens(session.ID, planAddress, http.StatusOK)
	answer(planPage)
	if again := b.opens(session.ID, planAddress, http.StatusOK); again.ID != first.ID {
		t.Fatal("two devices that open the same page take it from each other")
	}
	digest := sha256.Sum256([]byte(planPage))
	asked := b.answerWith(nodelink.MethodAgentPage, nodelink.AgentPageFound{Unchanged: true}, nil)
	if same := b.opens(session.ID, planAddress, http.StatusOK); same.ID != first.ID || (*asked)[0].(nodelink.AgentPageWanted).Known != hex.EncodeToString(digest[:]) {
		t.Fatalf("the unchanged page is %+v after %+v", same, (*asked)[0])
	}
	b.answerWith(nodelink.MethodAgentPage, nil, nodelink.ErrDisconnected)
	if kept := b.opens(session.ID, planAddress, http.StatusOK); kept.ID != first.ID || !kept.Kept {
		t.Fatalf("without the computer the page is %+v", kept)
	}
	answer("<title>Newer</title>")
	newer := b.opens(session.ID, planAddress, http.StatusOK)
	if newer.ID == first.ID || newer.Title != "Newer" {
		t.Fatalf("the changed page is %+v", newer)
	}
	b.wantStored(first.ID, false)
	coretest.WantStatus(t, b.phone.Get("/agent-pages/"+first.ID).Code, http.StatusNotFound)
	b.answerWith(nodelink.MethodAgentPage, nil, nodelink.Errorf(nodelink.CodeNotFound, "this page is no longer on the computer"))
	b.opens(session.ID, planAddress, http.StatusNotFound)
	b.answerWith(nodelink.MethodAgentPage, nil, nodelink.Errorf(nodelink.CodeUnknownMethod, "agent.page is not supported here"))
	b.opens(session.ID, planAddress, http.StatusConflict)
}

func TestAPageStaysAsLongAsTheOutputOfItsSession(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	session := b.startOne()
	b.deliver(session.ID, state(1, 1, stateWorking), said(2, "It is in "+planAddress))
	shown := b.sentBy(workshop, []byte(planPage))
	b.shows(workshop, session, nodelink.AgentPageShown{AttachmentID: shown})
	b.answerWith(nodelink.MethodAgentPage, nodelink.AgentPageFound{AttachmentID: b.sentBy(workshop, []byte("<p>linked</p>"))}, nil)
	opened := b.opens(session.ID, planAddress, http.StatusOK).ID
	unused := b.sentBy(workshop, []byte(planPage))
	b.clock.advance(unusedKeptFor + time.Hour)
	if err := b.service.forgetUnused(t.Context()); err != nil {
		t.Fatal(err)
	}
	b.wantStored(shown, true)
	b.wantStored(opened, true)
	b.wantStored(unused, false)
	b.ends(session.ID)
	coretest.WantStatus(t, b.phone.Delete("/agent-sessions/"+session.ID).Code, http.StatusNoContent)
	b.wantStored(shown, false)
	b.wantStored(opened, false)
}

func TestATitleComesFromThePage(t *testing.T) {
	t.Parallel()
	for page, want := range map[string]string{
		"<title>A &amp; B</title>":                                  "A & B",
		"<!doctype html><html><head><title>\n Two\n lines </title>": "Two lines",
		"<body><svg><title>a bar</title></svg>":                     "the plan",
		"<svg><title>a bar</title></svg>":                           "the plan",
		"<title></title>":                                           "the plan",
		"no page":                                                   "the plan",
		"<title>\u202Eabc</title>":                                  "abc",
	} {
		if got := pageTitle("", papers.Title(strings.NewReader(page), false), planAddress+"#second"); got != want {
			t.Errorf("%q is called %q, want %q", page, got, want)
		}
	}
	if got := pageTitle("", "", `C:\work\plan b.html`); got != "plan b" {
		t.Errorf("a page on Windows is called %q", got)
	}
	if got := pageTitle("", "", ""); got != untitledPage {
		t.Errorf("a page without any name is called %q", got)
	}
}
