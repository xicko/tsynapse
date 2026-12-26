package audit

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"
)

const day = 24 * time.Hour

func TestEntriesAreKeptFor180Days(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.record(t, "old")
	h.clock.advance(day)
	h.record(t, "new")

	h.clock.advance(179 * day)
	if err := h.service.expire(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got := h.targets(t); got != "new,old" {
		t.Fatalf("after 180 days %q is left", got)
	}
	h.clock.advance(time.Millisecond)
	if err := h.service.expire(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got := h.targets(t); got != "new" {
		t.Fatalf("past 180 days %q is left", got)
	}
}

func TestOldEntriesGoWhenTheHubStarts(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.record(t, "old")
	h.clock.advance(200 * day)
	h.record(t, "new")

	restarted := New(h.dependencies)
	inBackground(t, func(ctx context.Context) {
		if err := restarted.Run(ctx); err != nil {
			t.Errorf("Run() = %v", err)
		}
	})
	until.True(t, "the old entry is deleted", func() bool { return h.targets(t) == "new" })
}

func TestStoppingIsNotAFailure(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	ctx, stop := context.WithCancel(t.Context())
	stop()
	if err := h.service.Run(ctx); err != nil {
		t.Fatalf("Run() = %v", err)
	}
	if logs := h.logs.String(); logs != "" {
		t.Fatalf("logged %s", logs)
	}
}

func TestExpiryGoesOnAfterAFailure(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.record(t, "old")
	h.clock.advance(200 * day)
	h.execute(t, "ALTER TABLE audit_entries RENAME TO hidden_entries")
	inBackground(t, func(ctx context.Context) { h.service.expireEvery(ctx, 10*time.Millisecond) })
	until.True(t, "the failure is logged", func() bool {
		return strings.Contains(h.logs.String(), "delete old audit entries")
	})

	h.execute(t, "ALTER TABLE hidden_entries RENAME TO audit_entries")
	until.True(t, "the old entry is deleted", func() bool { return h.targets(t) == "" })
	h.record(t, "later")
	h.clock.advance(181 * day)
	until.True(t, "a later entry is deleted too", func() bool { return h.targets(t) == "" })
}
