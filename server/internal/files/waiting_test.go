package files

import (
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
)

const receivingPhone = "n5"

func newHarnessWithPhone(t *testing.T) *harness {
	t.Helper()
	h := newHarnessWithComputer(t)
	h.fixture.Devices.Items = append(h.fixture.Devices.Items, core.Device{ID: receivingPhone, Name: "pocket.example.ts.net", ReceivesFiles: true})
	return h
}

func (h *harness) sendTo(recipientID, key string, content []byte) File {
	h.t.Helper()
	h.callAs(coretest.Caller.DeviceID)
	got := h.proposeWith(key, map[string]any{"name": "a.jpg", "mediaType": "image/jpeg", "sizeBytes": len(content), "recipientId": recipientID})
	h.want(got, http.StatusCreated)
	id := coretest.Decode[Upload](h.t, got.body).ID
	if len(content) > 0 {
		h.wantAppended(h.append(id, 0, content), int64(len(content)), "complete")
	}
	return h.file(id)
}

func (h *harness) waitingPage(query url.Values) core.Page[File] {
	h.t.Helper()
	got := h.get("/waiting-files?" + query.Encode())
	h.want(got, http.StatusOK)
	return coretest.Decode[core.Page[File]](h.t, got.body)
}

func (h *harness) waitingHere() []string {
	h.t.Helper()
	ids := []string{}
	for _, file := range h.waitingPage(nil).Items {
		ids = append(ids, file.ID)
	}
	return ids
}

func (h *harness) reportAs(deviceID, fileID, body string) answer {
	h.t.Helper()
	h.callAs(deviceID)
	return h.call(http.MethodPut, "/files/"+fileID+"/delivery", map[string]string{"Content-Type": "application/json"}, strings.NewReader(body))
}

func TestAPhoneSeesOnlyTheFilesThatAreForIt(t *testing.T) {
	t.Parallel()
	h := newHarnessWithPhone(t)
	first := h.sendTo(receivingPhone, "request-1", pattern(10, 1))
	second := h.sendTo(receivingPhone, "request-2", nil)
	h.sendTo(computer, "request-3", pattern(10, 1))
	h.store("for everybody", pattern(10, 1))
	if here := h.waitingHere(); len(here) != 0 {
		t.Fatalf("the sender is told about %q", here)
	}

	h.callAs(receivingPhone)
	page := h.waitingPage(url.Values{"limit": {"1"}})
	if len(page.Items) != 1 || page.Items[0].ID != first.ID || page.Items[0].MediaType != "image/jpeg" || page.NextCursor == "" {
		t.Fatalf("the first page is %+v", page)
	}
	rest := h.waitingPage(url.Values{"limit": {"1"}, "cursor": {page.NextCursor}})
	if len(rest.Items) != 1 || rest.Items[0].ID != second.ID || rest.NextCursor != "" {
		t.Fatalf("the second page is %+v", rest)
	}
	h.want(h.get("/waiting-files?cursor=x"), http.StatusBadRequest)
}

func TestAPhoneReportsWhatItTook(t *testing.T) {
	t.Parallel()
	h := newHarnessWithPhone(t)
	file := h.sendTo(receivingPhone, "request-1", pattern(10, 1))
	for _, other := range []string{coretest.Caller.DeviceID, computer} {
		h.want(h.reportAs(other, file.ID, `{}`), http.StatusForbidden)
	}
	h.want(h.reportAs(receivingPhone, newID(t), `{}`), http.StatusNotFound)
	h.want(h.reportAs(receivingPhone, file.ID, `{"problem":"`+strings.Repeat("a", longestProblem+1)+`"}`), http.StatusUnprocessableEntity)
	h.want(h.reportAs(receivingPhone, file.ID, `{"problem":"\u0000"}`), http.StatusUnprocessableEntity)

	h.want(h.reportAs(receivingPhone, file.ID, `{"problem":"it has no room"}`), http.StatusNoContent)
	if got := h.file(file.ID); got.DeliveryProblem == nil || *got.DeliveryProblem != "it has no room" || got.DeliveredAt != nil {
		t.Fatalf("the file is %+v", got)
	}
	h.clock.advance(time.Minute)
	h.want(h.reportAs(receivingPhone, file.ID, `{}`), http.StatusNoContent)
	got := h.file(file.ID)
	if got.DeliveryProblem != nil || got.DeliveredAt == nil || !got.DeliveredAt.Equal(h.clock.Now()) {
		t.Fatalf("the delivered file is %+v", got)
	}
	if here := h.waitingHere(); len(here) != 0 {
		t.Fatalf("still waiting: %q", here)
	}
	h.want(h.reportAs(receivingPhone, file.ID, `{}`), http.StatusNoContent)
	h.want(h.reportAs(receivingPhone, file.ID, `{"problem":"too late"}`), http.StatusNoContent)
	if count := h.events.count(events.FileUpdated, file.ID); count != 2 {
		t.Fatalf("published %d updates, want 2", count)
	}
	arrivals := coretest.Decode[core.Page[FileArrival]](t, h.get("/file-arrivals").body).Items
	if len(arrivals) != 1 || arrivals[0].RecipientID != receivingPhone || arrivals[0].Way != wayHub {
		t.Fatalf("the history is %+v", arrivals)
	}
}

func TestAPhoneIsWokenOnlyForItsOwnFiles(t *testing.T) {
	t.Parallel()
	h := newHarnessWithPhone(t)
	h.fixture.Devices.Items = append(h.fixture.Devices.Items, core.Device{ID: "n6", Name: "older.example.ts.net"})
	h.sendTo(receivingPhone, "request-1", pattern(10, 1))
	h.sendTo("n6", "request-2", pattern(10, 1))
	h.sendTo(computer, "request-3", pattern(10, 1))
	if nudged := h.fixture.Push.Nudged(core.NudgeFiles); !slices.Equal(nudged, []string{receivingPhone}) {
		t.Fatalf("woke %q", nudged)
	}
	if sent := h.fixture.Push.Sent(); len(sent) != 0 {
		t.Fatalf("pushed %+v for files that are for one device", sent)
	}
}

func TestALongListOfWaitingFilesHasNoGaps(t *testing.T) {
	t.Parallel()
	h := newHarnessWithPhone(t)
	sent := []string{}
	for number := range 5 {
		sent = append(sent, h.sendTo(receivingPhone, "request-"+strconv.Itoa(number), nil).ID)
	}
	h.callAs(receivingPhone)
	seen := []string{}
	query := url.Values{"limit": {"2"}}
	for {
		page := h.waitingPage(query)
		for _, file := range page.Items {
			seen = append(seen, file.ID)
		}
		if page.NextCursor == "" {
			break
		}
		query.Set("cursor", page.NextCursor)
	}
	if !slices.Equal(seen, sent) {
		t.Fatalf("saw %q, want %q", seen, sent)
	}
}
