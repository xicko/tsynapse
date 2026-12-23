package notes

import (
	"context"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const unknownNote = "0197a1b2-0000-7000-8000-000000000000"

func TestListPagesAcrossEqualTimestamps(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	for _, body := range []string{"1", "2", "3", "4", "5", "6"} {
		send(t, api, body)
	}

	first := list(t, api, "?limit=2")
	send(t, api, "7")
	coretest.WantStatus(t, api.Delete("/notes/"+first.Items[1].ID).Code, http.StatusNoContent)
	second := list(t, api, "?limit=2&cursor="+first.NextCursor)
	last := list(t, api, "?limit=2&cursor="+second.NextCursor)
	if got := bodies(first) + "|" + bodies(second) + "|" + bodies(last); got != "6,5|4,3|2,1" || last.NextCursor != "" {
		t.Fatalf("paged %s, then cursor %q", got, last.NextCursor)
	}
	if !first.Items[0].CreatedAt.Equal(last.Items[1].CreatedAt) {
		t.Fatal("the notes have different times")
	}
	if got := bodies(list(t, api, "")); got != "7,6,4,3,2,1" {
		t.Fatalf("listed %s", got)
	}
}

func TestListOfNothingIsEmpty(t *testing.T) {
	t.Parallel()
	response := newHarness(t).serve(t, phone).Get("/notes")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if body := response.Body.String(); !strings.Contains(body, `"items":[]`) || strings.Contains(body, "nextCursor") {
		t.Fatalf("answered %s", body)
	}
}

func TestListRefusesBadInput(t *testing.T) {
	t.Parallel()
	api := newHarness(t).serve(t, phone)
	for query, want := range map[string]int{
		"cursor=broken!": http.StatusBadRequest,
		"limit=0":        http.StatusUnprocessableEntity,
		"limit=101":      http.StatusUnprocessableEntity,
		"search=milk":    http.StatusUnprocessableEntity,
	} {
		if code := api.Get("/notes?" + query).Code; code != want {
			t.Errorf("%q answered %d, want %d", query, code, want)
		}
	}
}

func TestDeleteRemovesAndPublishesOnce(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	fromPhone, fromTablet := h.serve(t, phone), h.serve(t, tablet)
	kept := send(t, fromPhone, "kept")
	gone := send(t, fromPhone, "gone")

	var deleted, missing atomic.Int32
	var group sync.WaitGroup
	for range 8 {
		group.Go(func() {
			switch code := fromTablet.Delete("/notes/" + gone.ID).Code; code {
			case http.StatusNoContent:
				deleted.Add(1)
			case http.StatusNotFound:
				missing.Add(1)
			default:
				t.Errorf("answered %d", code)
			}
		})
	}
	group.Wait()
	if deleted.Load() != 1 || missing.Load() != 7 {
		t.Fatalf("%d requests deleted the note and %d missed it", deleted.Load(), missing.Load())
	}
	if taken := h.push.Withdrawn(); !slices.Equal(taken, []string{"note:" + gone.ID}) {
		t.Fatalf("the phones forget %v", taken)
	}

	if items := list(t, fromPhone, "").Items; len(items) != 1 || items[0] != kept {
		t.Fatalf("listed %+v, want %+v", items, kept)
	}
	want := publishedEvent{Type: events.NoteDeleted, Data: events.NoteData{NoteID: gone.ID}, Stored: 1}
	if published := h.events.all(); len(published) != 3 || !reflect.DeepEqual(published[2], want) {
		t.Fatalf("published %+v, want a last %+v", published, want)
	}
	if sent := h.push.Sent(); len(sent) != 2 {
		t.Fatalf("pushed %d messages, want one for each note", len(sent))
	}
}

func TestDeleteRefusesUnknownNotes(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	coretest.WantStatus(t, api.Delete("/notes/"+unknownNote).Code, http.StatusNotFound)
	coretest.WantStatus(t, api.Delete("/notes/milk").Code, http.StatusUnprocessableEntity)
	h.wantNoTrace(t)
}

func TestDeleteFinishesWhenTheCallerHangsUp(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	note := send(t, api, "Milk")
	ctx, hangUp := context.WithCancel(identity.WithCaller(t.Context(), phone))
	hangUp()
	if _, err := h.service.delete(ctx, &PathInput{NoteID: note.ID}); err != nil {
		t.Fatal(err)
	}
	if items := list(t, api, "").Items; len(items) != 0 || len(h.events.all()) != 2 {
		t.Fatalf("listed %+v and published %+v", items, h.events.all())
	}
}
