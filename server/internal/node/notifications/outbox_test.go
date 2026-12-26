package notifications

import (
	"log/slog"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type ownClock struct{ value time.Time }

func (c *ownClock) now() time.Time { return c.value }

func numbered(number int) nodelink.MirroredNotification {
	return nodelink.MirroredNotification{AppID: "app", Title: strconv.Itoa(number)}
}

func titles(box *outbox) []string {
	box.mutex.Lock()
	defer box.mutex.Unlock()
	found := make([]string, 0, len(box.entries))
	for _, entry := range box.entries {
		found = append(found, entry.content.Title)
	}
	return found
}

func large(app string, number int) nodelink.MirroredNotification {
	return nodelink.MirroredNotification{AppID: app, Title: strconv.Itoa(number), Body: strings.Repeat("x", 9_000)}
}

func first(box *outbox) string {
	batch := box.batch(1)
	if len(batch.Items) == 0 {
		return ""
	}
	return batch.Items[0].Content.Title
}

func TestTheOutboxKeepsThousandsAndThenTheNewest(t *testing.T) {
	t.Parallel()
	clock := &ownClock{value: noon}
	box := newOutbox(clock.now, slog.New(slog.DiscardHandler))
	for number := range 3_000 {
		clock.value = clock.value.Add(betweenTurnsOfApp)
		box.add(large("app", number))
	}
	kept := titles(box)
	if len(kept) < 1_500 || kept[len(kept)-1] != "2999" || kept[0] != strconv.Itoa(3_000-len(kept)) || box.bytes > mostBytes {
		t.Fatalf("kept %d from %s to %s with %d bytes", len(kept), kept[0], kept[len(kept)-1], box.bytes)
	}
	if box.leftOut != int64(3_000-len(kept)) {
		t.Fatalf("counted %d left out of 3000, kept %d", box.leftOut, len(kept))
	}
}

func TestNothingIsKeptTooLong(t *testing.T) {
	t.Parallel()
	clock := &ownClock{value: noon}
	box := newOutbox(clock.now, slog.New(slog.DiscardHandler))
	box.add(numbered(1))
	clock.value = noon.Add(time.Hour)
	box.add(numbered(2))
	clock.value = noon.Add(longestWait - time.Second)
	if first(box) != "1" {
		t.Fatal("a notification was dropped too early")
	}
	clock.value = noon.Add(longestWait)
	box.expire()
	if kept := titles(box); len(kept) != 1 || kept[0] != "2" {
		t.Fatalf("kept %v", kept)
	}
	clock.value = noon.Add(longestWait + time.Hour)
	if first(box) != "" {
		t.Fatal("the outbox gave out a notification that was too old")
	}
}

func TestAClockThatJumpsBackKeepsNothingForever(t *testing.T) {
	t.Parallel()
	clock := &ownClock{value: noon}
	box := newOutbox(clock.now, slog.New(slog.DiscardHandler))
	box.add(numbered(1))
	clock.value = noon.Add(-time.Minute)
	if first(box) == "" {
		t.Fatal("a small correction of the clock dropped a notification")
	}
	clock.value = noon.Add(-longestWait)
	if first(box) != "" {
		t.Fatal("a notification would have been kept for a month")
	}
}

func TestARefusedNotificationLetsTheOthersPass(t *testing.T) {
	t.Parallel()
	box := newOutbox((&ownClock{value: noon}).now, slog.New(slog.DiscardHandler))
	for number := range 3 {
		box.add(numbered(number))
	}
	box.moveBack(box.queue, 1)
	if next := box.batch(1); next.Items[0].Content.Title != "1" {
		t.Fatalf("%q is next, want 1", next.Items[0].Content.Title)
	}
	box.settle(box.queue, 2)
	if kept := titles(box); len(kept) != 2 || kept[0] != "2" || kept[1] != "0" {
		t.Fatalf("the order is %v, want 2 and 0", kept)
	}
	box.settle(box.queue, 4)
	box.moveBack(box.queue, 4)
	if kept := titles(box); len(kept) != 0 {
		t.Fatalf("a removed notification came back: %v", kept)
	}
}

func TestALoudAppDoesNotPushOutTheOthers(t *testing.T) {
	t.Parallel()
	clock := &ownClock{value: noon}
	box := newOutbox(clock.now, slog.New(slog.DiscardHandler))
	box.add(nodelink.MirroredNotification{AppID: "bank", Title: "payment"})
	for number := range 3_000 {
		clock.value = clock.value.Add(betweenTurnsOfApp)
		box.add(large("loud", number))
	}
	box.add(nodelink.MirroredNotification{AppID: "mail", Title: "invoice"})
	kept := titles(box)
	if kept[0] != "payment" || kept[len(kept)-1] != "invoice" || kept[len(kept)-2] != "2999" {
		t.Fatalf("kept %d: %s to %s", len(kept), kept[0], kept[len(kept)-1])
	}
}

func TestAnAppThatChangesItsNameLosesItsOldest(t *testing.T) {
	t.Parallel()
	box := newOutbox((&ownClock{value: noon}).now, slog.New(slog.DiscardHandler))
	for number := range 3_000 {
		box.add(large("app"+strconv.Itoa(number), number))
	}
	kept := titles(box)
	if kept[len(kept)-1] != "2999" || kept[0] != strconv.Itoa(3_000-len(kept)) {
		t.Fatalf("kept %d from %s to %s, want the newest", len(kept), kept[0], kept[len(kept)-1])
	}
}

func TestAProgramInALoopKeepsOnlyItsNewest(t *testing.T) {
	t.Parallel()
	clock := &ownClock{value: noon}
	box := newOutbox(clock.now, slog.New(slog.DiscardHandler))
	box.add(nodelink.MirroredNotification{AppID: "bank", Title: "payment"})
	for number := range 5_000 {
		clock.value = clock.value.Add(time.Millisecond)
		box.add(numbered(number))
	}
	kept := titles(box)
	if len(kept) < mostAtOnceOfApp || len(kept) > mostAtOnceOfApp+5 || kept[0] != "payment" || kept[len(kept)-1] != "4999" {
		t.Fatalf("kept %d: %s to %s", len(kept), kept[0], kept[len(kept)-1])
	}
	clock.value = clock.value.Add(time.Hour)
	box.expire()
	if len(box.paces) != 0 {
		t.Fatalf("the pace of %d quiet apps is still known", len(box.paces))
	}
}

func TestABatchHasALimit(t *testing.T) {
	t.Parallel()
	box := newOutbox((&ownClock{value: noon}).now, slog.New(slog.DiscardHandler))
	box.add(nodelink.MirroredNotification{AppID: "app", Title: "0", Body: strings.Repeat("<", 60_000)})
	for number := range 150 {
		box.add(numbered(number + 1))
	}
	box.add(nodelink.MirroredNotification{AppID: "app", Title: "large", Body: strings.Repeat("<", 60_000)})
	alone := box.batch(mostInBatch)
	if len(alone.Items) != 1 || alone.Remaining != 151 {
		t.Fatalf("a large one shares its batch with %d", len(alone.Items)-1)
	}
	box.settle(alone.QueueID, alone.Items[0].Sequence)
	full := box.batch(mostInBatch)
	if len(full.Items) != mostInBatch || full.Remaining != 51 || full.Items[0].Sequence != 2 {
		t.Fatalf("%d in a batch and %d remain", len(full.Items), full.Remaining)
	}
	box.settle(full.QueueID, 101)
	if rest := box.batch(mostInBatch); len(rest.Items) != 50 || rest.Remaining != 1 {
		t.Fatalf("%d in a batch and %d remain", len(rest.Items), rest.Remaining)
	}
}
