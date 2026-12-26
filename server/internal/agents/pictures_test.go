package agents

import (
	"net/http"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) showsPicture(session AgentSession, shown nodelink.AgentPictureShown) nodelink.AgentCrewAnswer {
	b.t.Helper()
	return (&crewBench{bench: b}).use(workshop, session, nodelink.ShowPicture, shown)
}

func TestAnAgentShowsAPictureInTheChat(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	session := b.startOne()
	if !b.node.started[0].Pictures {
		t.Fatal("the computer was not told that it may offer pictures")
	}
	content := pictureOf(t, 40, 30)
	id := b.sentBy(workshop, content)
	if answer := b.showsPicture(session, nodelink.AgentPictureShown{Text: "The new\nstart page", AttachmentID: id}); answer.Failed {
		t.Fatalf("the picture was refused: %s", answer.Text)
	}
	events := b.events(session.ID)
	shown := events[len(events)-1]
	want := AgentAttachment{ID: id, Name: "page.html", MediaType: "image/png", SizeBytes: int64(len(content))}
	if shown.Kind != kindPicture || shown.Text != "The new start page" || !slices.Equal(shown.Attachments, []AgentAttachment{want}) {
		t.Fatalf("the chat has %+v", shown)
	}
	if served := b.phone.Get("/agent-attachments/" + id + "/content"); served.Code != http.StatusOK || served.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("the picture comes with %d as %v", served.Code, served.Header())
	}
	b.deliver(session.ID, nodelink.AgentEvent{Number: 1, Run: 1, Kind: kindPicture, Text: "made up", Attachments: []string{id}})
	if after := b.events(session.ID); len(after) != len(events) {
		t.Fatal("a computer wrote a picture into the chat without the tool")
	}
}

func TestOnlyAPictureOfTheOwnComputerIsShown(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	session := b.startOne()
	reader := b.startAt(workshop, "/work/other", map[string]any{"approvalPolicy": "read_only"})
	for name, test := range map[string]struct {
		session AgentSession
		id      string
		want    error
	}{
		"a drawing with scripts":       {session, b.sentBy(workshop, []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>1</script></svg>`)), errPictureRefused},
		"a page":                       {session, b.sentBy(workshop, []byte(planPage)), errPictureRefused},
		"a picture that is too wide":   {session, b.sentBy(workshop, pictureOf(t, 9000, 1)), errPictureRefused},
		"half a picture":               {session, b.sentBy(workshop, pictureOf(t, 40, 30)[:20]), errPictureRefused},
		"what another computer sent":   {session, b.sentBy(attic, pictureOf(t, 2, 2)), errPictureLost},
		"a picture that is not there":  {session, uuid.NewString(), errPictureLost},
		"no picture":                   {session, "", errPictureLost},
		"a session that may only read": {reader, b.sentBy(workshop, pictureOf(t, 2, 2)), errOnlyReading},
	} {
		if answer := b.showsPicture(test.session, nodelink.AgentPictureShown{Text: name, AttachmentID: test.id}); !answer.Failed || answer.Text != test.want.Error() {
			t.Errorf("%s: %+v, want %q", name, answer, test.want)
		}
	}
}

func TestATurnAndASessionHaveRoomForSoManyPictures(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	session := b.startOne()
	b.deliver(session.ID, state(1, 1, stateWorking))
	id := b.sentBy(workshop, pictureOf(t, 2, 2))
	again := func() nodelink.AgentCrewAnswer {
		return b.showsPicture(session, nodelink.AgentPictureShown{Text: "One more", AttachmentID: id})
	}
	for range picturesInTurn {
		if answer := again(); answer.Failed {
			t.Fatal(answer.Text)
		}
	}
	if answer := again(); answer.Text != errManyPictures.Error() {
		t.Fatalf("a turn had one picture too many: %+v", answer)
	}
	b.deliver(session.ID, state(2, 1, stateIdle), prompted(3, "And the other page?"), state(4, 1, stateWorking))
	if answer := again(); answer.Failed {
		t.Fatalf("the next turn has no room: %s", answer.Text)
	}
	if _, err := b.fixture.Dependencies.Database.Exec(t.Context(), "UPDATE agent_attachments SET size_bytes = $2 WHERE id = $1", id, picturesOfSession/21); err != nil {
		t.Fatal(err)
	}
	if answer := again(); answer.Text != errTooManyPictures.Error() {
		t.Fatalf("the hub kept more: %+v", answer)
	}
}

func TestAPictureStaysAsLongAsItsSession(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	session := b.startOne()
	id := b.sentBy(workshop, pictureOf(t, 2, 2))
	if answer := b.showsPicture(session, nodelink.AgentPictureShown{Text: "The start page", AttachmentID: id}); answer.Failed {
		t.Fatal(answer.Text)
	}
	b.clock.advance(2 * unusedKeptFor)
	if err := b.service.forgetUnused(t.Context()); err != nil {
		t.Fatal(err)
	}
	b.wantStored(id, true)
	b.deliver(session.ID, state(1, 1, stateStopped))
	coretest.WantStatus(t, b.phone.Delete("/agent-sessions/"+session.ID).Code, http.StatusNoContent)
	b.wantStored(id, false)
}
