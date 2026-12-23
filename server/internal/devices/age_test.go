package devices

import (
	"net/http"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
)

func (b *bench) list() DeviceList {
	b.t.Helper()
	response := b.api.Get("/devices")
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[DeviceList](b.t, response.Body.Bytes())
}

func TestTheListSaysWhenItIsOld(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	syncedAt := b.clock.read()
	b.sync(phone())
	if list := b.list(); list.Outdated || list.SyncedAt == nil || !list.SyncedAt.Equal(syncedAt) {
		t.Fatalf("a new list says %v, %v", list.SyncedAt, list.Outdated)
	}
	b.clock.advance(outdatedAfter)
	b.start()
	if list := b.list(); !list.Outdated || !list.SyncedAt.Equal(syncedAt) {
		t.Fatalf("an old list after a restart says %v, %v", list.SyncedAt, list.Outdated)
	}
}

func TestTheAgeOfTheListIsAnnouncedOnce(t *testing.T) {
	t.Parallel()
	b := newBench(t, phone())
	announced := published{kind: events.DevicesSynced}
	wasOutdated := b.service.announceAge(false)
	b.wantEvents()
	b.clock.advance(outdatedAfter + time.Second)
	wasOutdated = b.service.announceAge(wasOutdated)
	wasOutdated = b.service.announceAge(wasOutdated)
	b.wantEvents(announced)
	b.sync(phone())
	b.service.announceAge(wasOutdated)
	b.wantEvents(announced)
}
