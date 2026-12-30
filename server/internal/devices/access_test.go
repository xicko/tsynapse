package devices

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"sync"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const spareID = "n4"

var (
	onPhone = identity.Caller{Login: "me@example.com", DeviceID: phoneID, DeviceName: "phone.example.ts.net"}
	onSpare = identity.Caller{Login: "me@example.com", DeviceID: spareID, DeviceName: "tablet.example.ts.net"}
)

type phoneApps struct {
	mutex   sync.Mutex
	cleared []string
	away    bool
	shut    []string
}

func (c *phoneApps) ReachesApp(context.Context, string) (bool, error) {
	return !c.away, nil
}

func (c *phoneApps) Clear(deviceID string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.cleared = append(c.cleared, deviceID)
}

type phonesForTests []string

func (c *phoneApps) CloseSitesOf(_ context.Context, deviceID string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.shut = append(c.shut, deviceID)
}

func (p phonesForTests) IsTestPhone(_ context.Context, deviceID string) (bool, error) {
	return slices.Contains(p, deviceID), nil
}

func newAccessBench(t *testing.T) (*bench, *phoneApps) {
	t.Helper()
	tablet := phone()
	tablet.ID, tablet.DNSName, tablet.HostName = spareID, "tablet.example.ts.net.", "tablet"
	current, apps := newBench(t, phone(), tablet), &phoneApps{}
	current.service.UseApps(apps)
	current.service.UseSites(apps)
	current.service.UseTestPhones(phonesForTests{})
	return current, apps
}

func (b *bench) as(caller identity.Caller) humatest.TestAPI {
	return coretest.Serve(b.t, b.service, caller)
}

func accessOf(deviceID string) string {
	return "/devices/" + deviceID + "/access"
}

func TestALostPhoneLosesItsAccessAndGetsItBack(t *testing.T) {
	t.Parallel()
	b, apps := newAccessBench(t)
	open, leave, isOpen := b.service.Enter(t.Context(), phoneID)
	defer leave()
	if !isOpen || open.Err() != nil {
		t.Fatal("a phone with access was refused")
	}
	other, leaveOther, _ := b.service.Enter(t.Context(), spareID)
	defer leaveOther()

	coretest.WantStatus(t, b.api.Delete(accessOf(phoneID)).Code, http.StatusNoContent)
	coretest.WantStatus(t, b.api.Delete(accessOf(phoneID)).Code, http.StatusNoContent)
	if !errors.Is(open.Err(), context.Canceled) || other.Err() != nil {
		t.Fatalf("what the phone had open ended with %v, that of another one with %v", open.Err(), other.Err())
	}
	if _, _, isOpen := b.service.Enter(t.Context(), phoneID); isOpen {
		t.Fatal("the phone came in again")
	}
	if taken := b.device(phoneID).AccessTaken; taken == nil || taken.By != "laptop" || taken.At.IsZero() {
		t.Fatalf("the phone says %+v", taken)
	}
	if found, err := b.service.Find(t.Context(), phoneID); err != nil || !found.HasNoAccess {
		t.Fatalf("others see %+v, %v", found, err)
	}
	b.wantEvents(published{kind: events.DeviceUpdated, deviceID: phoneID})

	restarted := New(b.Dependencies)
	if err := restarted.LoadAccess(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, _, isOpen := restarted.Enter(t.Context(), phoneID); isOpen {
		t.Fatal("a restart of the hub let the phone in")
	}

	coretest.WantStatus(t, b.as(onSpare).Put(accessOf(phoneID)).Code, http.StatusNoContent)
	if _, _, isOpen := b.service.Enter(t.Context(), phoneID); !isOpen {
		t.Fatal("the phone did not come in with its access")
	}
	if taken := b.device(phoneID).AccessTaken; taken != nil {
		t.Fatalf("the phone still says %+v", taken)
	}
	if !slices.Equal(apps.cleared, []string{phoneID}) {
		t.Fatalf("messages were taken from %q", apps.cleared)
	}
	if !slices.Equal(apps.shut, []string{phoneID}) {
		t.Fatalf("the pages of %q were closed", apps.shut)
	}
	b.wantAlerts("phone: It cannot use the hub any more. laptop took its access away", "phone: It can use the hub again, allowed by tablet")
	for _, sent := range b.Push.Sent() {
		if !sent.Urgent || !sent.OnlyPushed || sent.ExcludeDeviceID == "" {
			t.Errorf("sent %+v", sent)
		}
	}
	want := []coretest.AuditEntry{{Action: takeAccessAction, Target: phoneID, Outcome: core.Succeeded}, {Action: giveAccessAction, Target: phoneID, Outcome: core.Succeeded}}
	if got := b.Audit.Entries(); !slices.Equal(got, want) {
		t.Fatalf("the audit log has %+v", got)
	}
}

func TestWhoMayTakeTheAccessOfAPhone(t *testing.T) {
	t.Parallel()
	b, _ := newAccessBench(t)
	b.service.UseTestPhones(phonesForTests{"bench"})
	for name, one := range map[string]struct {
		caller identity.Caller
		target string
		want   int
	}{
		"a tagged machine":     {coretest.Machine, phoneID, http.StatusForbidden},
		"another person":       {identity.Caller{Login: "other@example.com", DeviceID: "n8"}, phoneID, http.StatusForbidden},
		"a phone for tests":    {identity.Caller{Login: "me@example.com", DeviceID: "bench"}, phoneID, http.StatusForbidden},
		"the phone itself":     {onPhone, phoneID, http.StatusConflict},
		"that of a computer":   {onPhone, laptopID, http.StatusConflict},
		"that of nobody known": {onPhone, "n99", http.StatusNotFound},
	} {
		coretest.WantStatus(t, b.as(one.caller).Delete(accessOf(one.target)).Code, one.want)
		if _, _, isOpen := b.service.Enter(t.Context(), one.target); !isOpen {
			t.Errorf("%s took it away", name)
		}
	}
	if entries := b.Audit.Entries(); len(entries) != 5 || slices.ContainsFunc(entries, func(entry coretest.AuditEntry) bool { return entry.Outcome != core.Refused }) {
		t.Fatalf("the audit log has %+v", entries)
	}
}

func TestTwoPhonesNeverTakeTheAccessOfEachOther(t *testing.T) {
	t.Parallel()
	b, _ := newAccessBench(t)
	var both sync.WaitGroup
	for caller, target := range map[*identity.Caller]string{&onPhone: spareID, &onSpare: phoneID} {
		api := b.as(*caller)
		both.Go(func() { api.Delete(accessOf(target)) })
	}
	both.Wait()
	_, _, phoneIsIn := b.service.Enter(t.Context(), phoneID)
	_, _, tabletIsIn := b.service.Enter(t.Context(), spareID)
	if phoneIsIn == tabletIsIn {
		t.Fatalf("the phone is in: %t, the tablet is in: %t", phoneIsIn, tabletIsIn)
	}
}
