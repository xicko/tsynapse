package audit

import (
	"context"
	"strconv"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
)

func TestRecordNamesTheActor(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	person := identity.Caller{Login: "me@example.com", DisplayName: "Me", DeviceID: "phone1", DeviceName: "phone"}
	machine := identity.Caller{DeviceID: "server1", DeviceName: "server", Tags: []string{"tag:server", "tag:backup"}}

	for _, actor := range []struct {
		ctx     context.Context
		outcome core.Outcome
		want    AuditEntry
	}{
		{identity.WithCaller(t.Context(), person), core.Succeeded, AuditEntry{ActorLogin: "me@example.com", DeviceID: "phone1", Outcome: "succeeded"}},
		{identity.WithCaller(t.Context(), machine), core.Refused, AuditEntry{ActorLogin: "tag:server,tag:backup", DeviceID: "server1", Outcome: "refused"}},
		{t.Context(), core.Failed, AuditEntry{ActorLogin: "system", DeviceID: "", Outcome: "failed"}},
	} {
		if err := h.service.Record(actor.ctx, "device.wake", "tablet1", actor.outcome); err != nil {
			t.Fatal(err)
		}
		got := h.list(t, "?limit=1").Items[0]
		if id, err := uuid.Parse(got.ID); err != nil || id.Version() != 7 {
			t.Errorf("the entry has the id %q", got.ID)
		}
		want := actor.want
		want.ID, want.At, want.Action, want.Title, want.Target = got.ID, h.clock.now(), "device.wake", "Wake a device", "tablet1"
		if got != want {
			t.Errorf("recorded %+v, want %+v", got, want)
		}
	}
}

func TestRecordOutlivesTheRequest(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	ctx, hangUp := context.WithCancel(identity.WithCaller(t.Context(), coretest.Caller))
	hangUp()
	if err := h.service.Record(ctx, "device.wake", "tablet1", core.Succeeded); err != nil {
		t.Fatal(err)
	}
	if got := h.list(t, "").Items; len(got) != 1 || got[0].ActorLogin != coretest.Caller.Login {
		t.Fatalf("recorded %+v", got)
	}
}

func TestRecordKeepsTextThatPostgresRefuses(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.record(t, "a\x00b\xffc")
	if got := h.targets(t); got != "a\uFFFDb\uFFFDc" {
		t.Fatalf("recorded %q", got)
	}
}

func TestRecordReportsWhatItCouldNotStore(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	if err := h.service.Record(t.Context(), "device.wake", "tablet1", core.Outcome("maybe")); err == nil {
		t.Fatal("an unknown outcome was recorded")
	}
	h.execute(t, "DROP TABLE audit_entries")
	if err := h.service.Record(t.Context(), "device.wake", "tablet1", core.Succeeded); err == nil {
		t.Fatal("a lost entry was not reported")
	}
}

func TestConcurrentRecordsAreAllListedOnce(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	const writers, each = 8, 15
	var group sync.WaitGroup
	for writer := range writers {
		group.Go(func() {
			for entry := range each {
				if err := h.service.Record(t.Context(), "device.wake", strconv.Itoa(writer*each+entry), core.Succeeded); err != nil {
					t.Error(err)
				}
			}
		})
	}
	group.Wait()

	seen := map[string]int{}
	query := "?limit=7"
	for {
		page := h.list(t, query)
		for _, item := range page.Items {
			seen[item.Target]++
		}
		if page.NextCursor == "" {
			break
		}
		query = "?limit=7&cursor=" + page.NextCursor
	}
	if len(seen) != writers*each {
		t.Fatalf("listed %d entries, want %d", len(seen), writers*each)
	}
	for target, times := range seen {
		if times != 1 {
			t.Errorf("entry %s was listed %d times", target, times)
		}
	}
}
