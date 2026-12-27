package agents

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const notesPath = "/home/me/notes/plan.md"

func (b *bench) left(sessionID string) []AgentArtifact {
	b.t.Helper()
	response := b.phone.Get("/agent-sessions/" + sessionID + "/artifacts?limit=50")
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[core.Page[AgentArtifact]](b.t, response.Body.Bytes()).Items
}

func (b *bench) wantLeft(sessionID string, want ...string) []AgentArtifact {
	b.t.Helper()
	left := b.left(sessionID)
	got, toReview, starred := make([]string, 0, len(left)), int64(0), int64(0)
	for _, one := range left {
		if one.Starred {
			starred++
		}
		mark := ""
		if !one.Reviewed {
			mark, toReview = " new", toReview+1
		}
		got = append(got, one.Kind+" "+one.Title+mark)
	}
	if !slices.Equal(got, want) {
		b.t.Fatalf("the agent left %q, want %q", got, want)
	}
	counted := AgentArtifactCount{Count: int64(len(want)), ToReview: toReview, Starred: starred}
	if shown := b.session(sessionID).Artifacts; (shown == nil) != (len(want) == 0) || shown != nil && *shown != counted {
		b.t.Fatalf("the session counts %+v, want %+v", shown, counted)
	}
	return left
}

func (b *bench) reviews(body map[string]any) {
	b.t.Helper()
	coretest.WantStatus(b.t, b.phone.Put("/agent-artifacts/reviewed", body).Code, http.StatusNoContent)
}

func named(path, title, content string) nodelink.AgentNamedFile {
	sum := sha256.Sum256([]byte(content))
	return nodelink.AgentNamedFile{Address: path, Path: path, Title: title, Sha256: hex.EncodeToString(sum[:]), Seal: strings.Repeat("a", hexadecimalOf)}
}

func naming(number int64, files ...nodelink.AgentNamedFile) nodelink.AgentEvent {
	text := "I wrote"
	for _, file := range files {
		text += " `" + file.Address + "`"
	}
	event := said(number, text)
	event.Names = files
	return event
}

func TestEverythingThatAnAgentLeavesIsInOneList(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	session := b.startOne()
	b.wantLeft(session.ID)
	b.deliver(session.ID, state(1, 1, stateWorking))
	page := b.sentBy(workshop, []byte(planPage))
	b.shows(workshop, session, nodelink.AgentPageShown{AttachmentID: page})
	picture := b.sentBy(workshop, pictureOf(t, 2, 2))
	b.showsPicture(session, nodelink.AgentPictureShown{Text: "The page now", AttachmentID: picture})
	b.deliver(session.ID, naming(2, named(notesPath, "My notes", "# My notes"), nodelink.AgentNamedFile{Address: "/b.md", Path: "/b.md"}))
	left := b.wantLeft(session.ID, "document My notes new", "picture The page now new", "page The plan new")
	if left[0].FileName != "plan.md" || left[0].Address != notesPath || left[0].Sequence != 4 || left[1].ContentID != picture || left[2].ContentID != page {
		t.Fatalf("the list is %+v", left)
	}
	b.reviews(map[string]any{"contentIds": []string{page}})
	b.wantLeft(session.ID, "document My notes new", "picture The page now new", "page The plan")
	b.deliver(session.ID, naming(3, named("/home/me/later.html", "Later", "later")))
	b.reviews(map[string]any{"sessionId": session.ID, "through": left[0].ID})
	b.wantLeft(session.ID, "page Later new", "document My notes", "picture The page now", "page The plan")
	coretest.WantStatus(t, b.phone.Put("/agent-artifacts/reviewed", map[string]any{"sessionId": session.ID}).Code, http.StatusUnprocessableEntity)
}

func TestTheListsHearOfWhatChangesInThem(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	session := b.startOne()
	b.deliver(session.ID, state(1, 1, stateWorking))
	told := 0
	hears := func(step string, want bool, act func()) {
		t.Helper()
		act()
		now := 0
		for _, published := range b.fixture.Events.Published() {
			if published == events.AgentArtifactsUpdated {
				now++
			}
		}
		if (now > told) != want {
			t.Fatalf("%s: the lists heard of it %d times", step, now-told)
		}
		told = now
	}
	hears("an answer", false, func() { b.deliver(session.ID, said(2, "I begin")) })
	hears("a document", true, func() { b.deliver(session.ID, naming(3, named(notesPath, "The plan", "first"))) })
	hears("the same again", false, func() { b.deliver(session.ID, naming(4, named(notesPath, "The plan", "first"))) })
	hears("a look at it", true, func() { b.reviews(map[string]any{"ids": []string{b.left(session.ID)[0].ID}}) })
	hears("another look", false, func() { b.reviews(map[string]any{"ids": []string{b.left(session.ID)[0].ID}}) })
	b.ends(session.ID)
	hears("the archive", true, func() {
		coretest.WantStatus(t, b.phone.Patch("/agent-sessions/"+session.ID, map[string]any{"archived": true}).Code, http.StatusOK)
	})
}

func TestANewVersionIsToReviewAgain(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	session := b.startOne()
	first := named(notesPath, "The plan", "first")
	b.deliver(session.ID, state(1, 1, stateWorking), naming(2, first, named("/home/me/other.md", "Other", "other")))
	before := b.wantLeft(session.ID, "document Other new", "document The plan new")
	b.reviews(map[string]any{"ids": []string{before[1].ID}})
	b.deliver(session.ID, naming(3, first))
	b.wantLeft(session.ID, "document Other new", "document The plan")
	b.deliver(session.ID, naming(4, named(notesPath, "The plan, shorter", "second")))
	b.wantLeft(session.ID, "document The plan, shorter new", "document Other new")
	b.reviews(map[string]any{"ids": []string{before[1].ID}})
	b.wantLeft(session.ID, "document The plan, shorter new", "document Other new")
	for _, content := range []string{planPage, planPage + " and more"} {
		b.shows(workshop, session, nodelink.AgentPageShown{AttachmentID: b.sentBy(workshop, []byte(content)), Path: "/work/app/page.html"})
	}
	b.wantLeft(session.ID, "page The plan new", "document The plan, shorter new", "document Other new")
}

func TestADocumentOutsideOfTheFolderOpensWithItsSeal(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	session := b.startOne()
	const content = "# My notes\n<script>"
	notes := named(notesPath, "", "older")
	b.deliver(session.ID, state(1, 1, stateWorking), naming(2, notes))
	b.wantLeft(session.ID, "document plan new")
	asked := b.answerWith(nodelink.MethodAgentPage, nodelink.AgentPageFound{AttachmentID: b.sentBy(workshop, []byte(content)), Path: notesPath}, nil)
	page := b.opens(session.ID, notesPath, http.StatusOK)
	if wanted := (*asked)[0].(nodelink.AgentPageWanted); wanted.Seal != notes.Seal || wanted.Path != notesPath || wanted.SessionID != session.ID {
		t.Fatalf("the computer was asked for %+v", wanted)
	}
	if !page.Markdown || page.Title != "My notes" {
		t.Fatalf("the document is %+v", page)
	}
	b.wantLeft(session.ID, "document plan new")
	b.reviews(map[string]any{"contentIds": []string{page.ID}})
	b.deliver(session.ID, naming(3, named(notesPath, "", content)))
	b.wantLeft(session.ID, "document plan")
	if document := b.phone.Get("/agent-pages/"+page.ID+"/document", "Sec-Fetch-Dest: iframe").Body.String(); !strings.Contains(document, "&lt;script&gt;") || strings.Contains(document, "<script>") {
		t.Fatalf("an older app gets %q", document)
	}
	for code, want := range map[nodelink.Code]int{nodelink.CodeInvalid: http.StatusConflict, nodelink.CodeUnfit: http.StatusUnprocessableEntity} {
		b.answerWith(nodelink.MethodAgentPage, nil, nodelink.Errorf(code, "this page is empty"))
		b.opens(session.ID, notesPath, want)
	}
}

func TestEachSpellingOfAFileOpensWithItsSeal(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	session := b.startOne()
	const content = "# The plan"
	full, short := named(notesPath, "The plan", content), named(notesPath, "The plan", content)
	short.Address = "~/notes/plan.md"
	b.deliver(session.ID, state(1, 1, stateWorking), naming(2, full, short))
	b.wantLeft(session.ID, "document The plan new")
	newer := named(notesPath, "The plan", content+", shorter")
	newer.Address = "../notes/plan.md"
	b.deliver(session.ID, naming(3, newer))
	for _, address := range []string{full.Address, short.Address, newer.Address} {
		asked := b.answerWith(nodelink.MethodAgentPage, nodelink.AgentPageFound{AttachmentID: b.sentBy(workshop, []byte(content)), Path: notesPath}, nil)
		b.opens(session.ID, address, http.StatusOK)
		if wanted := (*asked)[0].(nodelink.AgentPageWanted); wanted.Seal != full.Seal || wanted.Path != notesPath {
			t.Errorf("%s is asked for as %+v", address, wanted)
		}
	}
	b.shows(workshop, session, nodelink.AgentPageShown{AttachmentID: b.sentBy(workshop, []byte(content)), Path: notesPath})
	if left := b.wantLeft(session.ID, "document The plan new"); left[0].ContentID == "" {
		t.Fatalf("what the agent showed cannot be opened: %+v", left[0])
	}
	asked := b.answerWith(nodelink.MethodAgentPage, nil, nodelink.Errorf(nodelink.CodeNotFound, "gone"))
	b.opens(session.ID, short.Address, http.StatusNotFound)
	if wanted := (*asked)[0].(nodelink.AgentPageWanted); wanted.Seal != full.Seal {
		t.Errorf("an older link lost its seal: %+v", wanted)
	}
}

func TestPagesWithoutATitleStayApart(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	session := b.startOne()
	b.deliver(session.ID, state(1, 1, stateWorking))
	for _, content := range []string{"<p>one</p>", "<p>two</p>"} {
		b.shows(workshop, session, nodelink.AgentPageShown{AttachmentID: b.sentBy(workshop, []byte(content))})
	}
	b.wantLeft(session.ID, "page Page new", "page Page new")
}

func TestWhatAWorkerOnlyNamesIsForItsManager(t *testing.T) {
	t.Parallel()
	b := newCrewBench(t)
	worker := b.hired("workshop", "Shelves")
	b.reports(workshop, worker, state(1, 1, stateWorking), naming(2, named(notesPath, "Report", "report")))
	b.wantLeft(worker.ID, "document Report")
	b.shows(workshop, worker, nodelink.AgentPageShown{AttachmentID: b.sentBy(workshop, []byte(planPage))})
	b.wantLeft(worker.ID, "page The plan new", "document Report")
}

func TestAFileThatWentToADeviceIsInTheList(t *testing.T) {
	t.Parallel()
	b, _ := newDeviceBench(t)
	for range 2 {
		b.use(workshop, b.manager, nodelink.DeviceSend, nodelink.DeviceSendAsk{Device: "phone", Path: "out/report.pdf", SizeBytes: 10})
	}
	left := b.wantLeft(b.manager.ID, "file report.pdf new")
	if left[0].Recipient != "phone" || left[0].FileName != "report.pdf" {
		t.Fatalf("the list is %+v", left)
	}
	coretest.WantStatus(t, b.phone.Patch("/agent-artifacts/"+left[0].ID, map[string]any{"starred": true}).Code, http.StatusConflict)
}

func TestTheListOfWhatIsLeftHasPages(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	session := b.startOne()
	b.deliver(session.ID, state(1, 1, stateWorking))
	for number := range 5 {
		b.deliver(session.ID, naming(int64(number)+2, named(fmt.Sprintf("/home/me/%d.md", number), fmt.Sprint(number), "text")))
	}
	var titles []string
	for cursor, isFirst := "", true; isFirst || cursor != ""; isFirst = false {
		response := b.phone.Get("/agent-sessions/" + session.ID + "/artifacts?limit=2&cursor=" + cursor)
		coretest.WantStatus(t, response.Code, http.StatusOK)
		page := coretest.Decode[core.Page[AgentArtifact]](t, response.Body.Bytes())
		for _, one := range page.Items {
			titles = append(titles, one.Title)
		}
		cursor = page.NextCursor
	}
	if !slices.Equal(titles, []string{"4", "3", "2", "1", "0"}) {
		t.Fatalf("the pages hold %q", titles)
	}
}

func TestWhatWasThereBeforeCountsAsReviewed(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	session := b.startOne()
	b.deliver(session.ID, state(1, 1, stateWorking), said(2, "It is in "+planAddress))
	for _, content := range []string{planPage, planPage + " and more"} {
		b.shows(workshop, session, nodelink.AgentPageShown{AttachmentID: b.sentBy(workshop, []byte(content))})
	}
	b.showsPicture(session, nodelink.AgentPictureShown{Text: "The page now", AttachmentID: b.sentBy(workshop, pictureOf(t, 2, 2))})
	b.answerWith(nodelink.MethodAgentPage, nodelink.AgentPageFound{AttachmentID: b.sentBy(workshop, []byte("<title>Linked</title>"))}, nil)
	b.opens(session.ID, planAddress, http.StatusOK)
	migrations, err := database.Migrations()
	if err != nil {
		t.Fatal(err)
	}
	names, err := fs.Glob(migrations, "*_agents_artifacts*.sql")
	if err != nil {
		t.Fatal(err)
	}
	again := "DROP TABLE agent_artifacts;"
	for _, name := range names {
		content, err := fs.ReadFile(migrations, name)
		if err != nil {
			t.Fatal(err)
		}
		up, _, _ := strings.Cut(string(content), "-- +goose Down")
		again += up
	}
	if _, err := b.fixture.Dependencies.Database.Exec(t.Context(), again); err != nil {
		t.Fatal(err)
	}
	left := b.left(session.ID)
	titles := make([]string, 0, len(left))
	for _, one := range left {
		if !one.Reviewed || one.ContentID == "" {
			t.Errorf("%+v is to review", one)
		}
		titles = append(titles, fmt.Sprintf("%s %s %d", one.Kind, one.Title, one.Sequence))
	}
	slices.Sort(titles)
	if !slices.Equal(titles, []string{"page Linked 2", "page The plan 4", "picture The page now 5"}) {
		t.Fatalf("the list has %q", titles)
	}
	b.deliver(session.ID, naming(3, nodelink.AgentNamedFile{Address: planAddress, Path: "/work/app/the plan.html", Title: "Linked again", Sha256: strings.Repeat("b", hexadecimalOf), Seal: strings.Repeat("a", hexadecimalOf)}))
	b.wantLeft(session.ID, "page Linked again new", "picture The page now", "page The plan")
}
