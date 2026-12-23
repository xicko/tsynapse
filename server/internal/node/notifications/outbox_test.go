package notifications

import (
	"strconv"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type clock struct{ value time.Time }

func (c *clock) now() time.Time { return c.value }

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

func TestTheOutboxKeepsTheNewest(t *testing.T) {
	t.Parallel()
	box := newOutbox((&clock{value: noon}).now)
	for number := range mostWaiting + 50 {
		box.add(numbered(number))
	}
	kept := titles(box)
	if len(kept) != mostWaiting || kept[0] != "50" || kept[mostWaiting-1] != "249" {
		t.Fatalf("kept %d from %s to %s, want the newest %d", len(kept), kept[0], kept[len(kept)-1], mostWaiting)
	}
}

func TestNothingIsKeptLongerThanADay(t *testing.T) {
	t.Parallel()
	clock := &clock{value: noon}
	box := newOutbox(clock.now)
	box.add(numbered(1))
	clock.value = noon.Add(time.Hour)
	box.add(numbered(2))
	clock.value = noon.Add(longestWait - time.Second)
	if entry := box.next(); entry == nil || entry.content.Title != "1" {
		t.Fatal("a notification was dropped before a day had passed")
	}
	clock.value = noon.Add(longestWait)
	box.expire()
	if kept := titles(box); len(kept) != 1 || kept[0] != "2" {
		t.Fatalf("kept %v after a day", kept)
	}
	clock.value = noon.Add(longestWait + time.Hour)
	if box.next() != nil {
		t.Fatal("the outbox gave out a notification that was too old")
	}
}

func TestAClockThatJumpsBackKeepsNothingForever(t *testing.T) {
	t.Parallel()
	clock := &clock{value: noon}
	box := newOutbox(clock.now)
	box.add(numbered(1))
	clock.value = noon.Add(-time.Minute)
	if box.next() == nil {
		t.Fatal("a small correction of the clock dropped a notification")
	}
	clock.value = noon.Add(-48 * time.Hour)
	if box.next() != nil {
		t.Fatal("a notification would have been kept for three days")
	}
}

func TestARefusedNotificationLetsTheOthersPass(t *testing.T) {
	t.Parallel()
	box := newOutbox((&clock{value: noon}).now)
	for number := range 3 {
		box.add(numbered(number))
	}
	first := box.next()
	box.moveBack(first)
	box.remove(box.next())
	if kept := titles(box); len(kept) != 2 || kept[0] != "2" || kept[1] != "0" {
		t.Fatalf("the order is %v, want 2 and 0", kept)
	}
	box.remove(first)
	box.moveBack(first)
	if kept := titles(box); len(kept) != 1 {
		t.Fatalf("a removed notification came back: %v", kept)
	}
}

func TestRepeatsAreOnlyTheSameNotificationShownAgain(t *testing.T) {
	t.Parallel()
	clock := &clock{value: noon}
	seen := newRepeats(clock.now)
	again := chat("Hello")
	again.replaces = true
	if seen.has(chat("Hello")) {
		t.Fatal("the first one is a repeat")
	}
	for range 3 {
		clock.value = clock.value.Add(repeatWindow - time.Second)
		if !seen.has(again) {
			t.Fatal("the same notification was shown again and is not a repeat")
		}
	}
	if seen.has(chat("Hello")) {
		t.Fatal("a second message with the same text is a repeat")
	}
	changed := again
	changed.body = "Hello again"
	if seen.has(changed) {
		t.Fatal("a changed notification is a repeat")
	}
	clock.value = clock.value.Add(repeatWindow)
	if seen.has(again) {
		t.Fatal("a notification of long ago makes this one a repeat")
	}
	for number := range mostRemembered + 20 {
		seen.has(chat(strconv.Itoa(number)))
	}
	if len(seen.shown) != mostRemembered {
		t.Fatalf("remembers %d notifications, want %d", len(seen.shown), mostRemembered)
	}
}
