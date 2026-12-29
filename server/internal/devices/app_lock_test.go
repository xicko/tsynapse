package devices

import (
	"net/http"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
)

func lockOf(deviceID string) string {
	return "/devices/" + deviceID + "/app-lock"
}

func TestALostPhoneLocksItsAppAndSaysSo(t *testing.T) {
	t.Parallel()
	b, _ := newAccessBench(t)
	coretest.WantStatus(t, b.as(onPhone).Put(lockOf(phoneID), map[string]any{"locked": true}).Code, http.StatusNoContent)
	if lock := b.device(phoneID).AppLock; lock != nil {
		t.Fatalf("a phone that nobody asked says %+v", lock)
	}

	for _, answer := range []struct {
		isLocked bool
		state    string
	}{{true, lockClosed}, {false, lockOpen}} {
		coretest.WantStatus(t, b.api.Post(lockOf(phoneID)).Code, http.StatusAccepted)
		if lock := b.device(phoneID).AppLock; lock == nil || lock.State != lockAsked || lock.AskedBy != "laptop" || lock.AnsweredAt != nil {
			t.Fatalf("a phone that was asked says %+v", lock)
		}
		coretest.WantStatus(t, b.as(onPhone).Put(lockOf(phoneID), map[string]any{"locked": answer.isLocked}).Code, http.StatusNoContent)
		if lock := b.device(phoneID).AppLock; lock.State != answer.state || lock.AnsweredAt == nil {
			t.Fatalf("a phone that answered %t says %+v", answer.isLocked, lock)
		}
	}
	update := published{kind: events.DeviceUpdated, deviceID: phoneID}
	b.wantEvents(update, update, update, update)
	if nudged := b.Push.Nudged(core.NudgeLock); !slices.Equal(nudged, []string{phoneID, phoneID}) {
		t.Fatalf("the phone was woken by %+v", nudged)
	}
}

func TestWhoMayLockTheAppOfAPhone(t *testing.T) {
	t.Parallel()
	b, apps := newAccessBench(t)
	other := identity.Caller{Login: "other@example.com", DeviceID: "nOTHER"}
	tagged := identity.Caller{DeviceID: "nTAGGED"}
	coretest.WantStatus(t, b.as(other).Post(lockOf(phoneID)).Code, http.StatusForbidden)
	coretest.WantStatus(t, b.as(tagged).Post(lockOf(phoneID)).Code, http.StatusForbidden)
	coretest.WantStatus(t, b.as(onSpare).Put(lockOf(phoneID), map[string]any{"locked": true}).Code, http.StatusForbidden)
	apps.away = true
	coretest.WantStatus(t, b.api.Post(lockOf(phoneID)).Code, http.StatusConflict)
	coretest.WantStatus(t, b.api.Post(lockOf("nNOBODY")).Code, http.StatusNotFound)
	if lock := b.device(phoneID).AppLock; lock != nil {
		t.Fatalf("a refused request left %+v", lock)
	}
}
