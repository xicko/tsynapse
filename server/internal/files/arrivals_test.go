package files

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type arrivalPage struct {
	Items      []FileArrival `json:"items"`
	NextCursor string        `json:"nextCursor"`
}

func (h *harness) arrivals(query string) arrivalPage {
	h.t.Helper()
	got := h.get("/file-arrivals" + query)
	h.want(got, http.StatusOK)
	return coretest.Decode[arrivalPage](h.t, got.body)
}

func (h *harness) receivedDirectly(received nodelink.FileReceived) error {
	h.t.Helper()
	body, err := json.Marshal(received)
	if err != nil {
		h.t.Fatal(err)
	}
	_, err = h.service.LinkHandlers(computer)[nodelink.MethodFilesReceived](h.t.Context(), body, nil)
	return err
}

func contract(key string) nodelink.FileReceived {
	return nodelink.FileReceived{SenderID: "n9", Key: key, Name: "contract.pdf", SizeBytes: 1234, SecondsAgo: 60}
}

func TestAFileThatWentStraightIsInTheHistory(t *testing.T) {
	t.Parallel()
	h := newHarnessWithComputer(t)
	for range 2 {
		if err := h.receivedDirectly(contract(requestKey)); err != nil {
			t.Fatal(err)
		}
	}
	listed := h.arrivals("").Items
	if len(listed) != 1 {
		t.Fatalf("a report that came twice left %+v", listed)
	}
	want := FileArrival{ID: listed[0].ID, SenderID: "n9", RecipientID: computer, Name: "contract.pdf", SizeBytes: 1234, Way: wayDirect, ArrivedAt: listed[0].ArrivedAt}
	if listed[0] != want || !want.ArrivedAt.Equal(h.clock.Now().Add(-time.Minute)) {
		t.Fatalf("arrived = %+v, want %+v a minute ago", listed[0], want)
	}
	if told := h.events.count(events.FileArrived, ""); told != 1 {
		t.Fatalf("told %d times", told)
	}
	if page := coretest.Decode[page](t, h.get("/files").body); len(page.Items) != 0 {
		t.Fatalf("a file that went straight is listed on the hub: %+v", page.Items)
	}
}

func TestTheHistoryCountsWhatCameOfAGroup(t *testing.T) {
	t.Parallel()
	h := newHarnessWithComputer(t)
	group := map[string]any{"key": "trip-0001", "name": "Trip", "count": 3}
	upload := h.create(map[string]any{"name": "a", "sizeBytes": 0, "recipientId": computer, "group": group})
	h.delivered(computer, upload.ID, "")
	straight := contract(requestKey)
	straight.SenderID, straight.Group = coretest.Caller.DeviceID, &nodelink.FileGroup{Key: "trip-0001", Name: "Trip", Count: 3}
	if err := h.receivedDirectly(straight); err != nil {
		t.Fatal(err)
	}
	foreign := contract("another-key")
	foreign.Group = straight.Group
	if err := h.receivedDirectly(foreign); err != nil {
		t.Fatal(err)
	}
	listed := h.arrivals("").Items
	if len(listed) != 3 {
		t.Fatalf("the history has %+v", listed)
	}
	for index, arrived := range []int64{1, 2, 2} {
		if got := listed[index].Group; got == nil || *got != (ArrivedGroup{Key: "trip-0001", Name: "Trip", Count: 3, Arrived: arrived}) {
			t.Errorf("%s came in the group %+v, want %d of it", listed[index].Name, got, arrived)
		}
	}
	unnamed := contract("third-one-key")
	unnamed.Group = &nodelink.FileGroup{Key: "trip-0001"}
	if err := h.receivedDirectly(unnamed); err == nil {
		t.Error("a group without a name is taken")
	}
}

func TestAFileThatWentStraightIsNotMissingInItsGroup(t *testing.T) {
	t.Parallel()
	h := newHarnessWithComputer(t)
	membership := map[string]any{"key": "trip-0001", "name": "Trip", "count": 3}
	proposed := h.proposeWith("through-the-hub", map[string]any{"name": "empty", "sizeBytes": 0, "recipientId": computer, "group": membership})
	h.want(proposed, http.StatusCreated)
	groupID := h.entries("").Items[0].Group.ID
	report := func(sender, key string) {
		t.Helper()
		straight := contract(key)
		straight.SenderID, straight.Group = sender, &nodelink.FileGroup{Key: "trip-0001", Name: "Trip", Count: 3}
		if err := h.receivedDirectly(straight); err != nil {
			t.Fatal(err)
		}
	}
	for _, step := range []struct {
		sender, key string
		count       int64
	}{
		{"n9", "of-somebody-else", 3},
		{coretest.Caller.DeviceID, "through-the-hub", 3},
		{coretest.Caller.DeviceID, "straight-0001", 2},
		{coretest.Caller.DeviceID, "straight-0002", 1},
	} {
		report(step.sender, step.key)
		if group := h.group(groupID); group.Count != step.count || group.Arrived != 1 {
			t.Errorf("after %s the group has %d of %d files, want 1 of %d", step.key, group.Arrived, group.Count, step.count)
		}
	}
}

func TestAFileThatWasDeliveredStaysInTheHistory(t *testing.T) {
	t.Parallel()
	h := newHarnessWithComputer(t)
	file := h.sendToComputer(requestKey, pattern(10, 1))
	h.delivered(computer, file.ID, "it has no space for this file")
	if early := h.arrivals("").Items; len(early) != 0 {
		t.Fatalf("a file that was not taken is in the history: %+v", early)
	}
	h.delivered(computer, file.ID, "")
	h.delivered(computer, file.ID, "")
	if err := h.receivedDirectly(nodelink.FileReceived{SenderID: coretest.Caller.DeviceID, Key: requestKey, Name: "a.txt", SizeBytes: 10}); err != nil {
		t.Fatal(err)
	}
	h.want(h.remove("/files/"+file.ID), http.StatusNoContent)
	listed := h.arrivals("").Items
	if len(listed) != 1 || listed[0].Way != wayHub || listed[0].SenderID != coretest.Caller.DeviceID || !listed[0].ArrivedAt.Equal(h.clock.Now()) {
		t.Fatalf("the history is %+v", listed)
	}
}

func TestTheHistoryEndsAfterThirtyDaysOrByHand(t *testing.T) {
	t.Parallel()
	h := newHarnessWithComputer(t)
	for number := range 5 {
		if err := h.receivedDirectly(contract("request-" + strconv.Itoa(number))); err != nil {
			t.Fatal(err)
		}
		h.clock.advance(24 * time.Hour)
	}
	first := h.arrivals("?limit=3")
	rest := h.arrivals("?limit=3&cursor=" + first.NextCursor)
	if len(first.Items) != 3 || len(rest.Items) != 2 || rest.NextCursor != "" || !first.Items[0].ArrivedAt.After(rest.Items[1].ArrivedAt) {
		t.Fatalf("the pages are %+v and %+v", first, rest)
	}
	h.want(h.get("/file-arrivals?cursor=!!"), http.StatusBadRequest)

	h.clock.advance(arrivalLifetime - 3*24*time.Hour - time.Hour)
	if err := h.service.expire(t.Context()); err != nil {
		t.Fatal(err)
	}
	if left := h.arrivals("").Items; len(left) != 3 {
		t.Fatalf("%d files are left in the history, want 3", len(left))
	}
	for range 2 {
		h.want(h.remove("/file-arrivals"), http.StatusNoContent)
	}
	if left := h.arrivals("").Items; len(left) != 0 {
		t.Fatalf("the cleared history still holds %+v", left)
	}
	if told := h.events.count(events.FileArrivalsCleared, ""); told != 1 {
		t.Fatalf("told %d times that the history was cleared", told)
	}
}

func TestAnArrivalThatIsNotValidIsRefused(t *testing.T) {
	t.Parallel()
	h := newHarnessWithComputer(t)
	for name, change := range map[string]func(*nodelink.FileReceived){
		"no sender":    func(received *nodelink.FileReceived) { received.SenderID = "" },
		"no key":       func(received *nodelink.FileReceived) { received.Key = "" },
		"no name":      func(received *nodelink.FileReceived) { received.Name = "" },
		"a long name":  func(received *nodelink.FileReceived) { received.Name = strings.Repeat("ö", longestName+1) },
		"a long key":   func(received *nodelink.FileReceived) { received.Key = strings.Repeat("k", longestID+1) },
		"a zero byte":  func(received *nodelink.FileReceived) { received.Name = "a\x00b" },
		"a wrong size": func(received *nodelink.FileReceived) { received.SizeBytes = -1 },
		"a huge size":  func(received *nodelink.FileReceived) { received.SizeBytes = largestFile + 1 },
	} {
		received := contract(requestKey)
		change(&received)
		if err := h.receivedDirectly(received); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Errorf("a report with %s got %v", name, err)
		}
	}
	for _, seconds := range []int64{-5, 1 << 62} {
		received := contract("clock-" + strconv.FormatInt(seconds, 10))
		received.SecondsAgo = seconds
		if err := h.receivedDirectly(received); err != nil {
			t.Fatal(err)
		}
	}
	for _, arrival := range h.arrivals("").Items {
		if arrival.ArrivedAt.After(h.clock.Now()) || arrival.ArrivedAt.Before(h.clock.Now().Add(-arrivalLifetime)) {
			t.Fatalf("a wrong clock put an arrival at %v", arrival.ArrivedAt)
		}
	}
}
