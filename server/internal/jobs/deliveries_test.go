package jobs

import (
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
)

func (h *harness) told(reference, state string, devices ...string) {
	h.t.Helper()
	deliveries := []core.Delivery{}
	for _, deviceID := range devices {
		deliveries = append(deliveries, core.Delivery{Provider: "fcm", DeviceID: deviceID, State: state})
	}
	h.service.NoteDeliveries(h.t.Context(), reference, deliveries)
}

func wentTo(run JobRun) string {
	if run.Delivery == nil {
		return "unknown"
	}
	states := []string{}
	for _, one := range run.Delivery.Targets {
		states = append(states, one.DeviceID+" "+one.State)
	}
	return strings.Join(states, ", ")
}

func TestARunSaysWhereItsMessageWent(t *testing.T) {
	onFakeClock(t, "2026-01-05T12:00:10Z", func(hub *harness) {
		job := hub.create(reminder("Break", "0 18 * * *"))
		hub.runNow(job.ID)
		synctest.Wait()
		reference := hub.push.kept()[0].Reference
		if got := wentTo(hub.allRuns(job.ID)[0]); got != "unknown" {
			t.Fatalf("before anybody said so it went to %q", got)
		}
		hub.events.take()
		hub.told(reference, core.DeliveryWaiting)
		if got := wentTo(hub.allRuns(job.ID)[0]); got != "" {
			t.Fatalf("without a device it went to %q", got)
		}
		if got := hub.events.take(); !slices.Equal(got, []published{{events.JobUpdated, job.ID}}) {
			t.Fatalf("without a device it published %v", got)
		}
		hub.told(reference, core.DeliveryWaiting, "n1", "n2", "n3")
		if got := hub.events.take(); len(got) != 0 {
			t.Fatalf("published %v before anything arrived", got)
		}
		hub.told(reference, core.DeliverySent, "n3")
		hub.told(reference, core.DeliveryDropped, "n1")
		if got := hub.events.take(); !slices.Equal(got, []published{{events.JobUpdated, job.ID}, {events.JobUpdated, job.ID}}) {
			t.Fatalf("published %v", got)
		}
		if got := wentTo(*hub.read(job.ID).LastRun); got != "n1 dropped, n2 waiting, n3 sent" {
			t.Fatalf("it went to %q", got)
		}
		hub.jump(longestUseful + time.Minute)
		if got := wentTo(hub.allRuns(job.ID)[0]); got != "n1 dropped, n2 dropped, n3 sent" {
			t.Fatalf("a day later it went to %q", got)
		}
		hub.told(job.ID+"/"+uuid.NewString(), core.DeliverySent, "n1")
		hub.told("something else", core.DeliverySent, "n1")
		if got := hub.events.take(); len(got) != 0 {
			t.Fatalf("published %v for a run that is not there", got)
		}
	})
}

func TestRunsThatBecomeOneNoLongerSayWhereTheyWent(t *testing.T) {
	onFakeClock(t, "2026-01-05T00:00:10Z", func(hub *harness) {
		job := hub.create(reminder("Break", "* * * * *"))
		for range newestRuns + 3 {
			hub.sleep(time.Minute)
			for _, message := range hub.push.kept() {
				hub.told(message.Reference, core.DeliverySent, "n1")
			}
		}
		for _, run := range hub.allRuns(job.ID) {
			want := "n1 sent"
			if run.Count > 0 {
				want = "unknown"
			}
			if got := wentTo(run); got != want {
				t.Fatalf("the run %+v went to %q, want %q", run, got, want)
			}
		}
	})
}
