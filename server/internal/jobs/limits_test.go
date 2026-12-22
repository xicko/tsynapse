package jobs

import (
	"fmt"
	"net/http"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

func (h *harness) fillWithChecks() {
	h.t.Helper()
	h.execute(`INSERT INTO jobs (name, kind, schedule, parameters)
		SELECT 'Check ' || number, 'health_check', '* * * * *', '{"url": "https://shop.example/health"}'
		FROM generate_series(1, $1::int) AS number`, jobLimit)
}

func TestTheNumberOfJobsIsLimited(t *testing.T) {
	onFakeClock(t, "2026-01-05T12:00:10Z", func(hub *harness) {
		hub.fillWithChecks()
		coretest.WantStatus(t, hub.api.Post("/jobs", reminder("Break", "0 9 * * *")).Code, http.StatusConflict)
		page := hub.list("?limit=1")
		hub.change(page.Items[0].ID, map[string]any{"name": "Last"})
		hub.remove(page.Items[0].ID)
		hub.create(reminder("Break", "0 9 * * *"))
	})
}

func TestChecksThatHangLeaveRoomForEverythingElse(t *testing.T) {
	onFakeClock(t, "2026-01-05T11:59:50Z", func(hub *harness) {
		hub.site.slowDown(checkTimeout)
		hub.fillWithChecks()
		hub.execute("DELETE FROM jobs WHERE name = 'Check 1'")
		prompt := hub.create(reminder("Break", "0 12 * * *"))

		hub.sleepUntil("2026-01-05T12:00:00Z")
		hub.wantPushes("Break: Stand up")
		hub.wantStarts(prompt.ID, "2026-01-05T12:00:00Z")
		if visits, _ := hub.site.counts(); visits != simultaneousChecks {
			t.Fatalf("%d checks at once, want %d", visits, simultaneousChecks)
		}

		hub.sleepUntil("2026-01-05T12:00:59Z")
		if visits, _ := hub.site.counts(); visits != jobLimit-1 {
			t.Fatalf("%d checks in the first minute, want %d", visits, jobLimit-1)
		}
		if _, busiest := hub.site.counts(); busiest != simultaneousChecks {
			t.Fatalf("%d checks at once, want %d", busiest, simultaneousChecks)
		}
		for _, job := range hub.list("?limit=100").Items {
			if job.LastRun == nil || job.LastRun.Status != statusSucceeded {
				t.Fatalf("%s: lastRun = %+v", job.Name, job.LastRun)
			}
		}
	})
}

func TestACheckThatWaitsForItsTurnCanBeStopped(t *testing.T) {
	onFakeClock(t, "2026-01-05T12:00:10Z", func(hub *harness) {
		hub.site.slowDown(time.Hour)
		var last Job
		for index := range simultaneousChecks + 2 {
			body := healthCheck("0 18 * * *")
			body["name"] = fmt.Sprintf("Check %d", index)
			last = hub.create(body)
			hub.runNow(last.ID)
			synctest.Wait()
		}
		waiting := hub.list("?limit=2").Items[1]
		hub.remove(last.ID)
		if visits, _ := hub.site.counts(); visits != simultaneousChecks {
			t.Fatalf("%d visits, want %d", visits, simultaneousChecks)
		}
		if left := hub.service.active.count(); left != simultaneousChecks+1 {
			t.Fatalf("%d runs are left, want %d", left, simultaneousChecks+1)
		}
		hub.stop()
		if run := hub.read(waiting.ID).LastRun; run.Status != statusFailed || run.Message != stoppedMessage {
			t.Fatalf("lastRun = %+v", run)
		}
		hub.wantPushes()
	})
}
