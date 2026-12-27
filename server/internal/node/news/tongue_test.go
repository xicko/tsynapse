package news

import (
	"log/slog"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/wording"
)

func TestTheNewsAreInTheLanguageOfThisComputer(t *testing.T) {
	t.Parallel()
	d := newDesktop(t)
	d.reads()
	d.hub.answers["/devices/desk"] = `{"id":"desk","config":{"language":"mn"}}`
	d.hub.answers["/files"] = `{"items":[
		{"id":"6","deviceId":"phone","name":"e.txt"},{"id":"5","deviceId":"phone","name":"d.txt"},
		{"id":"4","deviceId":"phone","name":"c.txt"},{"id":"3","deviceId":"phone","name":"b.txt"}]}`
	d.hub.answers["/agent-approvals"] = `{"items":[{"id":"7","sessionId":"none","kind":"question"}]}`
	ctx := wording.ForReader(t.Context(), newTongue(d.hub, slog.New(slog.DiscardHandler)).spoken(t.Context()))
	pieces, failed := d.reader.read(ctx, topics)
	if len(failed) != 0 {
		t.Fatalf("failed %v", failed)
	}
	told := each(digest(ctx, pieces), func(one told) Message { return Message{Title: one.Title, Body: one.Body} })
	want := []Message{
		{Title: "Агентад таны зөвшөөрөл хэрэгтэй", Body: "Танаас нэг зүйл асууж байна"},
		{Title: "My phone", Body: "4 шинэ файл"},
	}
	if !slices.Equal(told, want) {
		t.Fatalf("told %+v, want %+v", told, want)
	}
}

func TestTheLanguageIsAskedAgainAfterAProblem(t *testing.T) {
	t.Parallel()
	d := newDesktop(t)
	tongue := newTongue(d.hub, slog.New(slog.DiscardHandler))
	if spoken := tongue.spoken(t.Context()); spoken != wording.English {
		t.Fatalf("without an answer it is %d", spoken)
	}
	d.hub.answers["/devices/desk"] = `{"config":{"language":"mn"}}`
	for range 2 {
		if spoken := tongue.spoken(t.Context()); spoken != wording.Mongolian {
			t.Fatalf("the language is %d", spoken)
		}
	}
	if asked := len(d.hub.asked); asked != 3 {
		t.Fatalf("asked the hub %d times: %v", asked, d.hub.asked)
	}
}
