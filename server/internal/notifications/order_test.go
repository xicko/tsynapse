package notifications

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"
)

func at(moment time.Time) map[string]any {
	return map[string]any{"postedAt": moment.Format(time.RFC3339Nano)}
}

func TestALateBatchSortsIntoItsPlace(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	fromPhone, fromTablet := h.serve(t, phone), h.serve(t, tablet)
	now := h.clock.now()
	h.mirrorBatch(t, fromTablet, tablet, h.batch(nil,
		item(1, map[string]any{"body": "tablet, early", "postedAt": now.Add(-5 * time.Hour).Format(time.RFC3339)}),
		item(2, map[string]any{"body": "tablet, late", "postedAt": now.Add(-time.Minute).Format(time.RFC3339)})))
	h.mirrorBatch(t, fromPhone, phone, h.batch(nil,
		item(1, map[string]any{"body": "phone, first", "postedAt": now.Add(-6 * time.Hour).Format(time.RFC3339)}),
		item(2, map[string]any{"body": "phone, second", "postedAt": now.Add(-2 * time.Hour).Format(time.RFC3339)})))
	wantOutcome(t, mirror(t, fromPhone, phone, map[string]any{
		"body": "old app", "postedAt": now.Add(-3 * time.Hour).Format(time.RFC3339),
	}), outcomeStored)

	want := "tablet, late,phone, second,old app,tablet, early,phone, first"
	if got := bodies(list(t, fromPhone, nil)); got != want {
		t.Fatalf("listed %q, want %q", got, want)
	}
}

func TestPagesStayStableWhileALateBatchArrives(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	now := h.clock.now()
	var early, late []map[string]any
	for minute := range 40 {
		early = append(early, item(minute+1, at(now.Add(time.Duration(minute-100)*time.Minute))))
		late = append(late, item(minute+101, at(now.Add(time.Duration(minute-100)*time.Minute+30*time.Second))))
	}
	h.mirrorBatch(t, api, phone, h.batch(nil, early...))
	seen := map[string]int{}
	previous, cursor := now, ""
	for page := 0; page == 0 || cursor != ""; page++ {
		query := url.Values{"limit": {"7"}}
		if cursor != "" {
			query.Set("cursor", cursor)
		}
		read := list(t, api, query)
		for _, found := range read.Items {
			seen[found.Body]++
			if found.PostedAt.After(previous) {
				t.Fatalf("%s stands below %s", found.PostedAt, previous)
			}
			previous = found.PostedAt
		}
		cursor = read.NextCursor
		if page == 1 {
			h.mirrorBatch(t, api, phone, h.batch(nil, late...))
		}
	}
	for number := 1; number <= 40; number++ {
		if times := seen[fmt.Sprintf("message %d", number)]; times != 1 {
			t.Fatalf("message %d was listed %d times", number, times)
		}
	}
}

func TestItemsOfOneMillisecondKeepTheirOrder(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	var items []map[string]any
	var want []string
	for sequence := 1; sequence <= mostInBatch; sequence++ {
		items = append(items, item(sequence, nil))
		want = append([]string{fmt.Sprintf("message %d", sequence)}, want...)
	}
	h.mirrorBatch(t, api, phone, h.batch(nil, items...))
	if got := bodies(list(t, api, url.Values{"limit": {"100"}})); got != strings.Join(want, ",") {
		t.Fatalf("listed %q", got)
	}
}

func TestAWrongClockIsCorrected(t *testing.T) {
	t.Parallel()
	for name, wrong := range map[string]time.Duration{"an hour ahead": time.Hour, "an hour behind": -time.Hour, "a year ahead": 365 * 24 * time.Hour} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h := newHarness(t)
			api := h.serve(t, phone)
			now := h.clock.now()
			h.mirrorBatch(t, api, phone, h.batch(map[string]any{"sentAt": now.Add(wrong).Format(time.RFC3339)},
				item(1, at(now.Add(wrong-10*time.Minute)))))
			if got := list(t, api, nil).Items[0].PostedAt; !got.Equal(now.Add(-10 * time.Minute)) {
				t.Fatalf("shown at %s, want ten minutes before %s", got, now)
			}
		})
	}
}

func TestATimeNobodyCanBelieveBecomesTheArrival(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	now := h.clock.now()
	h.mirrorBatch(t, api, phone, h.batch(nil,
		item(1, map[string]any{"body": "real", "postedAt": now.Add(-time.Minute).Format(time.RFC3339)}),
		item(2, map[string]any{"body": "from 1970", "postedAt": "1970-01-01T00:00:07Z"}),
		item(3, map[string]any{"body": "from next year", "postedAt": now.Add(365 * 24 * time.Hour).Format(time.RFC3339)})))
	page := list(t, api, nil)
	if got := bodies(page); got != "from next year,from 1970,real" {
		t.Fatalf("listed %q", got)
	}
	if !page.Items[0].PostedAt.Equal(now) || !page.Items[1].PostedAt.Equal(now) {
		t.Fatalf("shown at %s and %s, want %s", page.Items[0].PostedAt, page.Items[1].PostedAt, now)
	}
}

func TestASmallDifferenceOfTheClocksChangesNothing(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	posted := h.clock.now().Add(-5 * time.Minute)
	h.mirrorBatch(t, api, phone, h.batch(map[string]any{"sentAt": h.clock.now().Add(-clockTolerance).Format(time.RFC3339)}, item(1, at(posted))))
	if got := list(t, api, nil).Items[0].PostedAt; !got.Equal(posted) {
		t.Fatalf("shown at %s, want %s", got, posted)
	}
}
