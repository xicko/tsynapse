package notes

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/wording"
)

func TestCreateStoresPublishesAndPushes(t *testing.T) {
	t.Parallel()
	h := newHarness(t)

	response := h.serve(t, phone).Post("/notes", map[string]any{"body": "Milk,\n  eggs "})
	coretest.WantStatus(t, response.Code, http.StatusCreated)
	created := coretest.Decode[Note](t, response.Body.Bytes())
	want := Note{ID: created.ID, DeviceID: "phone1", DeviceName: "phone.example.ts.net", Body: "Milk,\n  eggs ", CreatedAt: h.now}
	if created.ID == "" || created != want {
		t.Fatalf("created %+v, want %+v", created, want)
	}
	if location := response.Header().Get("Location"); location != "/api/v1/notes/"+created.ID {
		t.Fatalf("the location is %q", location)
	}
	if items := list(t, h.serve(t, tablet), "").Items; len(items) != 1 || items[0] != want {
		t.Fatalf("listed %+v, want %+v", items, want)
	}

	wantEvents := []publishedEvent{{
		Type:   events.NoteCreated,
		Data:   events.NoteData{NoteID: created.ID, DeviceID: "phone1"},
		Stored: 1,
	}}
	if published := h.events.all(); !reflect.DeepEqual(published, wantEvents) {
		t.Fatalf("published %+v, want %+v", published, wantEvents)
	}
	wantMessages := []core.Message{{
		Title:           wording.AsIs("phone"),
		Body:            wording.AsIs("Milk,\n  eggs"),
		Category:        "note",
		Key:             "note:" + created.ID,
		Bundle:          "chat",
		Urgent:          true,
		OnComputers:     true,
		ExpiresAt:       created.CreatedAt.Add(7 * 24 * time.Hour),
		Data:            map[string]string{"noteId": created.ID, "deviceId": "phone1"},
		ExcludeDeviceID: "phone1",
	}}
	if sent := h.push.Sent(); !reflect.DeepEqual(sent, wantMessages) {
		t.Fatalf("pushed %+v, want %+v", sent, wantMessages)
	}
}

func TestPushExcludesWhoeverSentTheNote(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	send(t, h.serve(t, phone), "from the phone")
	send(t, h.serve(t, tablet), "from the tablet")
	sent := h.push.Sent()
	if len(sent) != 2 || sent[0].ExcludeDeviceID != "phone1" || sent[1].ExcludeDeviceID != "tablet1" || sent[1].Title.String() != "tablet" {
		t.Fatalf("pushed %+v", sent)
	}
}

func TestPushSaysTheNameThatTheOwnerChose(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.service.devices = &coretest.Devices{Items: []core.Device{{ID: phone.DeviceID, Name: phone.DeviceName, OwnName: "Dr. Pocket"}}}
	send(t, h.serve(t, phone), "from the phone")
	if sent := h.push.Sent(); len(sent) != 1 || sent[0].Title.String() != "Dr. Pocket" {
		t.Fatalf("pushed %+v", sent)
	}
}

func TestPushShowsAtMost200Characters(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	for _, note := range []struct{ body, want string }{
		{strings.Repeat("é", 200), strings.Repeat("é", 200)},
		{strings.Repeat("é", 201), strings.Repeat("é", 199) + "…"},
		{strings.Repeat("😀", 20000), strings.Repeat("😀", 199) + "…"},
		{strings.Repeat("\n", 500) + "Milk" + strings.Repeat(" ", 500), "Milk"},
	} {
		created := send(t, api, note.body)
		sent := h.push.Sent()
		if got := sent[len(sent)-1].Body; got.String() != note.want {
			t.Errorf("pushed %q, want %q", got, note.want)
		}
		if created.Body != note.body {
			t.Errorf("a note of %d bytes was stored with %d bytes", len(note.body), len(created.Body))
		}
	}
}

func TestBodyLimitsCountCharacters(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	for _, body := range []string{
		"",
		" \n\t ",
		"\x00",
		strings.Repeat("a", 20001),
		strings.Repeat("😀", 20001),
	} {
		response := api.Post("/notes", map[string]any{"body": body})
		if response.Code != http.StatusUnprocessableEntity || !strings.Contains(response.Body.String(), `"location":"body.body"`) {
			t.Errorf("%.10q answered %d %.200s", body, response.Code, response.Body)
		}
	}
	h.wantNoTrace(t)

	escaped := `{"body":"` + strings.Repeat(`\ud83d\ude00`, 20000) + `"}`
	response := api.Post("/notes", "Content-Type: application/json", strings.NewReader(escaped))
	coretest.WantStatus(t, response.Code, http.StatusCreated)
	for _, body := range []string{"a", strings.Repeat("a", 20000), strings.Repeat("😀", 20000)} {
		if created := send(t, api, body); created.Body != body {
			t.Errorf("a note of %d bytes was stored with %d bytes", len(body), len(created.Body))
		}
	}
}

func TestCreateRefusesWhatIsNotANote(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	for body, want := range map[string]int{
		`{}`:                                   http.StatusUnprocessableEntity,
		`{"body":null}`:                        http.StatusUnprocessableEntity,
		`{"body":7}`:                           http.StatusUnprocessableEntity,
		`{"body":"Milk","deviceId":"tablet1"}`: http.StatusUnprocessableEntity,
		`{"body":"Milk"`:                       http.StatusBadRequest,
	} {
		response := api.Post("/notes", "Content-Type: application/json", strings.NewReader(body))
		if response.Code != want {
			t.Errorf("%s answered %d, want %d", body, response.Code, want)
		}
	}
	h.wantNoTrace(t)
}

func TestCreateNeedsACaller(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	input := &CreateNoteInput{}
	input.Body.Body = "Milk"
	if _, err := h.service.create(t.Context(), input); err == nil {
		t.Fatal("a note without a sender was accepted")
	}
	h.wantNoTrace(t)
}

func TestCreateDropsWhatPostgresRefuses(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	response := api.Post("/notes", "Content-Type: application/json", strings.NewReader("{\"body\":\"a\\u0000b\xffc\\ud83d\"}"))
	coretest.WantStatus(t, response.Code, http.StatusCreated)
	if got := bodies(list(t, api, "")); got != "ab\uFFFDc\uFFFD" {
		t.Fatalf("stored %q", got)
	}
}

func TestCreateFinishesWhenTheSenderHangsUp(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	var pushed error
	var limited bool
	h.pushWith(func(ctx context.Context, _ core.Message) error {
		pushed = ctx.Err()
		_, limited = ctx.Deadline()
		return nil
	})
	ctx, hangUp := context.WithCancel(identity.WithCaller(t.Context(), phone))
	hangUp()
	input := &CreateNoteInput{}
	input.Body.Body = "Milk"
	if _, err := h.service.create(ctx, input); err != nil {
		t.Fatal(err)
	}
	if got := bodies(list(t, h.serve(t, phone), "")); got != "Milk" || len(h.events.all()) != 1 {
		t.Fatalf("stored %q and published %+v", got, h.events.all())
	}
	if pushed != nil || !limited {
		t.Fatalf("pushed with a context that ended with %v and has a deadline = %v", pushed, limited)
	}
}

func TestAFailedPushKeepsTheNote(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.pushWith(func(context.Context, core.Message) error { return errors.New("the queue is full") })
	api := h.serve(t, phone)
	created := send(t, api, "secret")
	if got := bodies(list(t, api, "")); got != "secret" {
		t.Fatalf("listed %q", got)
	}
	logs := h.logs.String()
	for _, want := range []string{"a note was not pushed", created.ID, "the queue is full"} {
		if !strings.Contains(logs, want) {
			t.Errorf("logged %s without %q", logs, want)
		}
	}
	if strings.Contains(logs, "secret") {
		t.Errorf("logged the note: %s", logs)
	}
}

func TestAnUnstoredNoteIsNotAnnounced(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	if _, err := h.database.Exec(t.Context(), "ALTER TABLE notes ADD CHECK (body <> 'secret')"); err != nil {
		t.Fatal(err)
	}
	response := h.serve(t, phone).Post("/notes", map[string]any{"body": "secret"})
	coretest.WantStatus(t, response.Code, http.StatusInternalServerError)
	if text := response.Body.String() + h.logs.String(); strings.Contains(text, "secret") {
		t.Fatalf("the failure reveals the note: %s", text)
	}
	h.wantNoTrace(t)
}

func TestNotesSurviveARestart(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	created := send(t, h.serve(t, phone), "Milk")
	h.now = h.now.Add(5 * 365 * 24 * time.Hour)
	h.service = New(h.dependencies)
	if err := h.service.clean(t.Context()); err != nil {
		t.Fatal(err)
	}
	if items := list(t, h.serve(t, tablet), "").Items; len(items) != 1 || items[0] != created {
		t.Fatalf("listed %+v, want %+v", items, created)
	}
}
