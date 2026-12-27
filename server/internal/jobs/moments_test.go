package jobs

import (
	"errors"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
)

type momentsTold struct {
	mutex sync.Mutex
	told  []core.MomentKind
	jobs  []string
}

func (m *momentsTold) note(moment core.Moment) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	if moment.IsNoNews {
		return
	}
	m.told = append(m.told, moment.Kind)
	m.jobs = append(m.jobs, moment.JobID)
}

func (h *harness) wantMoments(jobID string, want ...core.MomentKind) {
	h.t.Helper()
	synctest.Wait()
	h.moments.mutex.Lock()
	defer h.moments.mutex.Unlock()
	if !slices.Equal(h.moments.told, want) || slices.ContainsFunc(h.moments.jobs, func(told string) bool { return told != jobID }) {
		h.t.Fatalf("told %q about %q, want %q about %s", h.moments.told, h.moments.jobs, want, jobID)
	}
	h.moments.told, h.moments.jobs = nil, nil
}

func TestTheEndOfAJobIsTold(t *testing.T) {
	onFakeClock(t, "2026-01-05T12:00:10Z", func(hub *harness) {
		job := hub.create(reminder("Break", "0 18 * * *"))
		hub.wantMoments(job.ID)
		hub.runNow(job.ID)
		hub.wantMoments(job.ID, core.MomentJobDone)
		hub.push.failWith(errors.New("no"))
		hub.runNow(job.ID)
		hub.wantMoments(job.ID, core.MomentJobFailed)
	})
}

func TestAHealthCheckTellsOnlyAChange(t *testing.T) {
	onFakeClock(t, "2026-01-05T12:00:30Z", func(hub *harness) {
		job := hub.create(healthCheck("* * * * *"))
		hub.sleep(2 * time.Minute)
		hub.wantMoments(job.ID)
		hub.site.set(false, down)
		hub.sleep(3 * time.Minute)
		hub.wantMoments(job.ID, core.MomentJobFailed)
		hub.site.set(true, up)
		hub.sleep(3 * time.Minute)
		hub.wantMoments(job.ID, core.MomentJobDone)
	})
}

func TestTheEndOfAPromptIsTold(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		job := hub.create(often("0 21 * * *", newPrompt(map[string]any{"whenAway": "skip"}), nil))
		hub.sleepUntil("2026-07-01T21:01:00Z")
		hub.wantMoments(job.ID)
		hub.agents.finish()
		hub.sleep(time.Minute)
		hub.wantMoments(job.ID, core.MomentJobDone)
		hub.agents.set(func() { hub.agents.away = true })
		hub.sleepUntil("2026-07-02T21:10:00Z")
		hub.wantRun(job.ID, "skipped", "the computer is not connected")
		hub.wantMoments(job.ID)
	})
}
