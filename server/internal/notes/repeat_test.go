package notes

import (
	"net/http"
	"sync"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

const key = "Idempotency-Key: note-0000001"

func TestTheSameRequestAgainStoresAndAnnouncesOnce(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	first := coretest.Decode[Note](t, api.Post("/notes", key, map[string]any{"body": "Milk"}).Body.Bytes())

	again := api.Post("/notes", key, map[string]any{"body": "Milk"})
	coretest.WantStatus(t, again.Code, http.StatusCreated)
	if repeated := coretest.Decode[Note](t, again.Body.Bytes()); repeated != first {
		t.Fatalf("answered %+v, want %+v", repeated, first)
	}
	if location := again.Header().Get("Location"); location != "/api/v1/notes/"+first.ID {
		t.Fatalf("the location is %q", location)
	}
	h.wantOne(t)
}

func TestRequestsAtTheSameTimeStoreOneNote(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	codes := make([]int, 8)
	var sending sync.WaitGroup
	for index := range codes {
		sending.Go(func() {
			codes[index] = api.Post("/notes", key, map[string]any{"body": "Milk"}).Code
		})
	}
	sending.Wait()
	for _, code := range codes {
		coretest.WantStatus(t, code, http.StatusCreated)
	}
	h.wantOne(t)
}

func TestAKeyBelongsToOneTextOfOneDevice(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	coretest.WantStatus(t, h.serve(t, phone).Post("/notes", key, map[string]any{"body": "Milk"}).Code, http.StatusCreated)
	coretest.WantStatus(t, h.serve(t, phone).Post("/notes", key, map[string]any{"body": "Eggs"}).Code, http.StatusConflict)
	h.wantOne(t)
	coretest.WantStatus(t, h.serve(t, tablet).Post("/notes", key, map[string]any{"body": "Eggs"}).Code, http.StatusCreated)
	if got := bodies(list(t, h.serve(t, phone), "")); got != "Eggs,Milk" {
		t.Fatalf("listed %q", got)
	}
}

func TestNotesWithoutAKeyAreAllStored(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	send(t, api, "Milk")
	send(t, api, "Milk")
	if items := list(t, api, "").Items; len(items) != 2 {
		t.Fatalf("%d notes were stored, want 2", len(items))
	}
	response := api.Post("/notes", "Idempotency-Key: a b", map[string]any{"body": "Milk"})
	coretest.WantStatus(t, response.Code, http.StatusUnprocessableEntity)
}

func (h *harness) wantOne(t *testing.T) {
	t.Helper()
	stored := len(list(t, h.serve(t, phone), "").Items)
	published, pushed := len(h.events.all()), len(h.push.Sent())
	if stored != 1 || published != 1 || pushed != 1 {
		t.Fatalf("stored %d, published %d and pushed %d, want one of each", stored, published, pushed)
	}
}
