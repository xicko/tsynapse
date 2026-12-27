package files

import (
	"fmt"
	"maps"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	day       = 24 * time.Hour
	threeDays = 3 * 24 * 60 * 60
)

func (h *harness) leaveFor(name string, limit map[string]any) File {
	h.t.Helper()
	content := pattern(10, 1)
	fields := map[string]any{"name": name, "sizeBytes": len(content), "recipientId": computer}
	maps.Copy(fields, limit)
	upload := h.create(fields)
	h.wantAppended(h.append(upload.ID, 0, content), int64(len(content)), "complete")
	return h.file(upload.ID)
}

func (h *harness) sweepFor(duration time.Duration) {
	h.t.Helper()
	for range int(duration / time.Hour) {
		h.clock.advance(time.Hour)
		h.sweep()
	}
}

func (h *harness) wantPushed(want ...core.Message) {
	h.t.Helper()
	sent := h.fixture.Push.Sent()
	if len(sent) != len(want) {
		h.t.Fatalf("pushed %+v, want %d messages", sent, len(want))
	}
	for index, message := range want {
		if sent[index].Title.String() != message.Title.String() || sent[index].Body.String() != message.Body.String() || sent[index].Data["fileId"] != message.Data["fileId"] {
			h.t.Fatalf("message %d is %+v, want %+v", index, sent[index], message)
		}
	}
}

func (h *harness) wantExpiry(id string, want time.Time) {
	h.t.Helper()
	if expiry := h.file(id).ExpiresAt; expiry == nil || !expiry.Equal(want) {
		h.t.Fatalf("the file expires at %v, want %s", expiry, want)
	}
}

func newHarnessWithNamedComputer(t *testing.T) *harness {
	t.Helper()
	h := newHarnessWithComputer(t)
	h.fixture.Devices.Items[1].Name = "desk.example.ts.net"
	return h
}

func TestTheChosenTimeStartsAtTheDelivery(t *testing.T) {
	t.Parallel()
	h := newHarnessWithNamedComputer(t)
	content := h.leaveFor("a.mp4", map[string]any{"keepSeconds": threeDays})
	empty := h.create(map[string]any{"name": "empty", "sizeBytes": 0, "recipientId": computer, "keepSeconds": threeDays})
	for _, id := range []string{content.ID, empty.ID} {
		h.wantExpiry(id, h.clock.Now().Add(undeliveredLifetime))
	}

	h.sweepFor(5 * day)
	if got := h.waiting(computer); len(got) != 2 {
		t.Fatalf("after 5 days %d files wait, want 2", len(got))
	}
	h.delivered(computer, content.ID, "it has no room")
	h.wantExpiry(content.ID, h.clock.Now().Add(undeliveredLifetime-5*day))
	h.delivered(computer, content.ID, "")
	h.wantExpiry(content.ID, h.clock.Now().Add(3*day))

	h.sweepFor(3*day - time.Hour)
	h.file(content.ID)
	h.sweepFor(time.Hour)
	h.want(h.get("/files/"+content.ID), http.StatusNotFound)
	h.wantPushed()
}

func TestALongerTimeThanTheHubWaitsIsKept(t *testing.T) {
	t.Parallel()
	h := newHarnessWithNamedComputer(t)
	long := h.leaveFor("long", map[string]any{"keepSeconds": int64(90 * day / time.Second)})
	h.wantExpiry(long.ID, h.clock.Now().Add(90*day))
	if always := h.leaveFor("always", nil); always.ExpiresAt != nil {
		t.Fatalf("a file without a limit expires at %s", always.ExpiresAt)
	}
}

func TestAFileThatIsNeverDeliveredIsNotDeletedInSilence(t *testing.T) {
	t.Parallel()
	h := newHarnessWithNamedComputer(t)
	file := h.leaveFor("a.mp4", map[string]any{"keepSeconds": threeDays})
	h.sweepFor(undeliveredLifetime - noticePeriod - time.Hour)
	h.wantPushed()

	warning := core.Message{
		Title: wording.AsIs("A file still waits for desk"),
		Body:  wording.AsIs("a.mp4 is deleted from the hub in a day, unless desk takes it before."),
		Data:  map[string]string{"fileId": file.ID},
	}
	h.sweepFor(noticePeriod)
	h.wantPushed(warning)
	if sent := h.fixture.Push.Sent()[0]; !sent.EndsAt.Equal(h.clock.Now().Add(time.Hour)) || sent.Quiet {
		t.Fatalf("the warning is %+v", sent)
	}

	h.sweepFor(time.Hour)
	h.want(h.get("/files/"+file.ID), http.StatusNotFound)
	h.wantOnDisk(file.ID, false)
	h.wantPushed(warning, core.Message{
		Title: wording.AsIs("A file never reached desk"),
		Body:  wording.AsIs("a.mp4 was deleted from the hub, because its time was over."),
	})
	if h.events.count(events.FileDeleted, file.ID) != 1 {
		t.Fatal("the deletion was not published once")
	}
}

func TestTheReasonOfAFailedDeliveryIsTold(t *testing.T) {
	t.Parallel()
	h := newHarnessWithNamedComputer(t)
	h.fixture.Devices.Items[1].OwnName = "Reading corner"
	file := h.leaveFor("a.mp4", map[string]any{"keepSeconds": threeDays})
	h.delivered(computer, file.ID, "it has no space for this file")
	h.clock.advance(undeliveredLifetime - noticePeriod)
	h.sweep()
	h.wantPushed(core.Message{
		Title: wording.AsIs("A file still waits for Reading corner"),
		Body:  wording.AsIs("a.mp4 is deleted from the hub in a day, unless Reading corner takes it before. Reading corner could not take it: it has no space for this file."),
		Data:  map[string]string{"fileId": file.ID},
	})
}

func TestAFixedExpiryStaysAsItIs(t *testing.T) {
	t.Parallel()
	h := newHarnessWithNamedComputer(t)
	start := h.clock.Now()
	short := h.leaveFor("short", map[string]any{"expiresAt": start.Add(noticePeriod)})
	h.sweep()
	h.wantPushed()
	h.wantExpiry(short.ID, start.Add(noticePeriod))
	h.sweepFor(noticePeriod)
	deleted := core.Message{Title: wording.AsIs("A file never reached desk"), Body: wording.AsIs("short was deleted from the hub, because its time was over.")}
	h.wantPushed(deleted)

	h.restart()
	long := h.leaveFor("long", map[string]any{"expiresAt": h.clock.Now().Add(2 * day)})
	h.sweepFor(day)
	h.wantExpiry(long.ID, h.clock.Now().Add(day))
	h.wantPushed(deleted, core.Message{
		Title: wording.AsIs("A file still waits for desk"),
		Body:  wording.AsIs("long is deleted from the hub in a day, unless desk takes it before."),
		Data:  map[string]string{"fileId": long.ID},
	})
}

func TestAHubThatWasOffGivesTheComputerADay(t *testing.T) {
	t.Parallel()
	h := newHarnessWithNamedComputer(t)
	file := h.leaveFor("a.mp4", map[string]any{"keepSeconds": threeDays})
	h.clock.advance(2 * undeliveredLifetime)
	h.sweep()
	h.wantExpiry(file.ID, h.clock.Now().Add(noticePeriod))
	if got := h.waiting(computer); len(got) != 1 {
		t.Fatalf("waiting = %q", got)
	}
	h.delivered(computer, file.ID, "")
	h.wantExpiry(file.ID, h.clock.Now().Add(3*day))
}

func TestManyUndeliveredFilesAreOneMessage(t *testing.T) {
	t.Parallel()
	h := newHarnessWithNamedComputer(t)
	for number := range 5 {
		h.leaveFor(fmt.Sprintf("%d.jpg", number), map[string]any{"keepSeconds": threeDays})
	}
	h.clock.advance(undeliveredLifetime - noticePeriod)
	h.sweep()
	h.clock.advance(noticePeriod)
	h.sweep()
	sent := h.fixture.Push.Sent()
	if len(sent) != 2 || sent[0].Title.String() != "5 files still wait for desk" || sent[1].Title.String() != "5 files never reached desk" || sent[0].Key == sent[1].Key {
		t.Fatalf("pushed %+v", sent)
	}
	for _, message := range sent {
		if strings.Count(message.Body.String(), ".jpg") != namedInPush || !strings.Contains(message.Body.String(), " and 2 more are ") && !strings.Contains(message.Body.String(), " and 2 more were ") {
			t.Errorf("the message says %q", message.Body)
		}
	}
}

func TestAFileStaysWhileItsComputerFetchesIt(t *testing.T) {
	t.Parallel()
	h := newHarnessWithNamedComputer(t)
	file := h.leaveFor("a.mp4", map[string]any{"keepSeconds": threeDays})
	h.sweepFor(undeliveredLifetime - noticePeriod)
	h.want(h.get("/files/"+file.ID+"/content"), http.StatusOK)
	h.wantExpiry(file.ID, h.clock.Now().Add(noticePeriod))

	h.callAs(computer)
	h.want(h.get("/files/"+file.ID+"/content"), http.StatusOK)
	h.wantExpiry(file.ID, h.clock.Now().Add(fetchingLifetime))
	h.sweepFor(fetchingLifetime - noticePeriod - time.Hour)
	if sent := h.fixture.Push.Sent(); len(sent) != 1 {
		t.Fatalf("pushed %+v", sent)
	}
	h.sweepFor(time.Hour)
	if got := h.waiting(computer); len(got) != 1 {
		t.Fatalf("waiting = %q", got)
	}
}
