package agents

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

func (b *bench) toReview() []string {
	b.t.Helper()
	response := b.phone.Get("/agent-artifacts?limit=50")
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	var titles []string
	for _, one := range coretest.Decode[core.Page[AgentArtifact]](b.t, response.Body.Bytes()).Items {
		titles = append(titles, one.Title+" of "+one.SessionTitle)
	}
	return titles
}

func (b *bench) reminders() []core.Message {
	b.t.Helper()
	before := len(b.fixture.Push.Sent())
	if err := b.service.remindOfArtifacts(b.t.Context()); err != nil {
		b.t.Fatal(err)
	}
	return b.fixture.Push.Sent()[before:]
}

func TestWhatIsLeftIsCountedInWords(t *testing.T) {
	t.Parallel()
	for want, kinds := range map[string][]string{
		"1 page to review":      {artifactPage},
		"2 documents to review": {artifactDocument, artifactDocument},
		"3 things to review":    {artifactPage, artifactPicture, artifactPage},
	} {
		if words := toReviewWords(kinds).String(); words != want {
			t.Errorf("%q is told as %q, want %q", kinds, words, want)
		}
	}
}

func TestTheMessageOfAFinishedAgentSaysWhatItLeft(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	session := b.startOne()
	b.deliver(session.ID, state(1, 1, stateWorking), naming(2, named(notesPath, "The plan", "first"), named("/home/me/b.md", "Notes", "b")), state(3, 1, stateIdle))
	sent := b.fixture.Push.Sent()
	told := sent[len(sent)-1]
	if told.Body.String() != "Finished on workshop, 2 documents to review" || told.Data["shows"] != core.ShowsArtifacts || told.Data["sessionId"] != session.ID {
		t.Fatalf("the owner hears %+v", told)
	}
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+session.ID+"/messages", map[string]any{"text": "go on"}).Code, http.StatusAccepted)
	b.deliver(session.ID, state(4, 1, stateWorking), said(5, "Done"), state(6, 1, stateIdle))
	sent = b.fixture.Push.Sent()
	if again := sent[len(sent)-1]; again.Body.String() != "Finished on workshop" || again.Data["shows"] != "" {
		t.Fatalf("the owner hears twice of the same: %+v", again)
	}
}

func TestWhatNobodyOpenedIsNamedOnceMoreByDay(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.fixture.Settings.Values.TimeZone = phoneZone
	b.until(20, 0)
	first, second := b.startOne(), b.startOne()
	b.deliver(first.ID, state(1, 1, stateWorking), naming(2, named("/a.md", "One", "1"), named("/b.md", "Two", "2")))
	b.deliver(second.ID, state(1, 1, stateWorking), naming(2, named("/c.html", "Three", "3"), named("/d.md", "Four", "4")))
	if early := b.reminders(); len(early) != 0 {
		t.Fatalf("the owner is reminded at once: %+v", early)
	}
	b.until(2, 0)
	if night := b.reminders(); len(night) != 0 {
		t.Fatalf("the owner is reminded at night: %+v", night)
	}
	b.until(9, 30)
	told := b.reminders()
	if len(told) != 1 || told[0].Title.String() != "4 things to review" || told[0].Body.String() != "Four, Three, Two, 1 more" || told[0].Data["shows"] != core.ShowsReview {
		t.Fatalf("the owner hears %+v", told)
	}
	b.clock.advance(5 * time.Hour)
	if again := b.reminders(); len(again) != 0 {
		t.Fatalf("the owner is reminded twice: %+v", again)
	}
}

func TestOneReminderCountsEverythingThatWaits(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.fixture.Settings.Values.TimeZone = phoneZone
	b.until(9, 0)
	session := b.startOne()
	b.deliver(session.ID, state(1, 1, stateWorking))
	var told []string
	step := func() {
		t.Helper()
		b.clock.advance(20 * time.Minute)
		for _, message := range b.reminders() {
			told = append(told, message.Title.String())
		}
	}
	for number := range 4 {
		path := fmt.Sprintf("/home/me/%d.md", number)
		b.deliver(session.ID, naming(int64(number)+2, named(path, path, path)))
		step()
	}
	for range 10 {
		step()
	}
	if !slices.Equal(told, []string{"4 documents to review"}) {
		t.Fatalf("the owner hears %q", told)
	}
	b.deliver(session.ID, naming(6, named("/home/me/late.md", "Late", "late")))
	for range 13 {
		step()
	}
	if !slices.Equal(told, []string{"4 documents to review", "5 documents to review"}) {
		t.Fatalf("the owner hears %q", told)
	}
}

type refusingPush struct{ core.Push }

func (refusingPush) Send(context.Context, core.Message) error { return errors.New("the queue is full") }

func TestAReminderThatWasNotSentComesLater(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.fixture.Settings.Values.TimeZone = phoneZone
	b.until(9, 0)
	session := b.startOne()
	b.deliver(session.ID, state(1, 1, stateWorking), naming(2, named(notesPath, "The plan", "first")))
	b.clock.advance(5 * time.Hour)
	working := b.service.push
	b.service.push = refusingPush{working}
	if err := b.service.remindOfArtifacts(t.Context()); err == nil {
		t.Fatal("a failed message is no error")
	}
	b.service.push = working
	if told := b.reminders(); len(told) != 1 || told[0].Title.String() != "1 document to review" {
		t.Fatalf("the owner hears %+v", told)
	}
}

func TestTheListOverAllSessionsHasWhatNobodyOpened(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	first, second := b.startOne(), b.startOne()
	b.deliver(first.ID, state(1, 1, stateWorking), naming(2, named("/a.md", "One", "1"), named("/b.md", "Two", "2")))
	b.deliver(second.ID, state(1, 1, stateWorking), naming(2, named("/c.html", "Three", "3")), state(3, 1, stateIdle))
	title := first.Title
	if titles := b.toReview(); !slices.Equal(titles, []string{"Three of " + second.Title, "Two of " + title, "One of " + title}) {
		t.Fatalf("the list has %q", titles)
	}
	b.reviews(map[string]any{"ids": []string{b.left(first.ID)[0].ID}})
	coretest.WantStatus(t, b.phone.Patch("/agent-sessions/"+second.ID, map[string]any{"archived": true}).Code, http.StatusOK)
	if titles := b.toReview(); !slices.Equal(titles, []string{"One of " + title}) {
		t.Fatalf("the list has %q", titles)
	}
	b.reviews(map[string]any{"through": b.left(first.ID)[1].ID})
	if titles := b.toReview(); titles != nil {
		t.Fatalf("the list still has %q", titles)
	}
	if withdrawn := b.fixture.Push.Withdrawn(); !slices.Contains(withdrawn, reviewKey) {
		t.Fatalf("the reminder stays on the phone: %q", withdrawn)
	}
}
