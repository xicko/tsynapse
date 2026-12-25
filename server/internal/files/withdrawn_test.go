package files

import (
	"net/http"
	"slices"
	"testing"
	"time"
)

func (h *harness) wantTakenBack(want ...string) {
	h.t.Helper()
	if taken := h.fixture.Push.Withdrawn(); !slices.Equal(taken, want) {
		h.t.Fatalf("took back %v, want %v", taken, want)
	}
}

func TestADeletedFileTakesItsMessageAlong(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	loose := h.store("loose", []byte("l"))
	trip := membership("trip-0001", "Trip", 2, "")
	first, second := h.storeIn(trip, "a", []byte("a")), h.storeIn(trip, "b", []byte("b"))
	h.want(h.remove("/files/"+loose.ID), http.StatusNoContent)
	h.wantTakenBack("file:" + loose.ID)
	h.want(h.remove("/files/"+first.ID), http.StatusNoContent)
	h.wantTakenBack("file:" + loose.ID)
	h.want(h.remove("/files/"+second.ID), http.StatusNoContent)
	h.wantTakenBack("file:"+loose.ID, "group:"+*first.GroupID)

	photos := h.storeIn(membership("photos-01", "Photos", 1, ""), "c", []byte("c"))
	h.want(h.remove("/file-groups/"+*photos.GroupID), http.StatusNoContent)
	h.wantTakenBack("file:"+loose.ID, "group:"+*first.GroupID, "group:"+*photos.GroupID)
}

func TestAnExpiredFileTakesItsMessageAlong(t *testing.T) {
	t.Parallel()
	h := newHarnessWithNamedComputer(t)
	waiting := h.leaveFor("waiting", map[string]any{"keepSeconds": threeDays})
	h.sweepFor(undeliveredLifetime - time.Hour)
	h.wantTakenBack()
	h.sweepFor(time.Hour)
	if taken := h.fixture.Push.Withdrawn(); !slices.Contains(taken, "file:"+waiting.ID) {
		t.Fatalf("took back %v", taken)
	}
}
