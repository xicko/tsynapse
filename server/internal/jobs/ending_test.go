package jobs

import (
	"net/http"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

const overAfterFailures = "claude in app: It does not run any more, because 3 runs in a row failed"

func (h *harness) nextRuns(result core.PromptState, count int) {
	h.t.Helper()
	h.agents.set(func() { h.agents.result = result })
	for range count {
		h.sleep(time.Hour)
	}
}

func TestAScheduleEndsAfterItsRuns(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		job := hub.create(often("30 * * * *", newPrompt(nil), map[string]any{"mostRuns": 2}))
		hub.nextRuns(core.PromptFinished, 1)
		hub.wantOver(job.ID, "", 1)
		hub.wantPushes()
		hub.nextRuns(core.PromptFinished, 1)
		if over := hub.wantOver(job.ID, "runs", 2); over.NextRunAt != nil {
			t.Fatalf("the next run is at %s", over.NextRunAt)
		}
		hub.wantPushes("claude in app: It does not run any more, because it ran 2 times")
		hub.restart(time.Minute)
		hub.nextRuns(core.PromptFinished, 2)
		hub.wantSent("check the logs", "check the logs")
		hub.wantPushes()
	})
}

func TestAScheduleEndsAtItsTime(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		job := hub.create(often("30 * * * *", newPrompt(nil), map[string]any{"endsAt": "2026-07-01T22:00:00Z"}))
		hub.nextRuns(core.PromptFinished, 1)
		hub.wantOver(job.ID, "", 1)
		hub.nextRuns(core.PromptFinished, 1)
		hub.wantOver(job.ID, "ended", 2)
		hub.wantPushes("claude in app: It does not run any more, because its next time is after its end. It ran 2 times")
		hub.nextRuns(core.PromptFinished, 2)
		hub.wantSent("check the logs", "check the logs")
		hub.wantPushes()
	})
}

func TestNothingWaitsBeyondTheEndOfASchedule(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		hub.agents.set(func() { hub.agents.away = true })
		job := hub.create(often("30 * * * *", newPrompt(nil), map[string]any{"endsAt": "2026-07-01T21:00:00Z"}))
		hub.sleepUntil("2026-07-01T21:01:00Z")
		hub.wantRun(job.ID, "skipped", "the computer is not connected")
		hub.wantOver(job.ID, "ended", 0)
		hub.agents.set(func() { hub.agents.away = false })
		hub.sleep(time.Hour)
		hub.wantSent()
	})
}

func TestAScheduleStopsAfterThreeFailuresInARow(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		job := hub.create(often("30 * * * *", newPrompt(map[string]any{"whenAway": "skip"}), nil))
		hub.nextRuns(core.PromptFailed, 2)
		hub.nextRuns(core.PromptFinished, 1)
		hub.nextRuns(core.PromptFailed, 2)
		hub.agents.set(func() { hub.agents.away = true })
		hub.sleep(time.Hour)
		hub.wantRun(job.ID, "skipped", "the computer is not connected")
		hub.wantOver(job.ID, "", 5)
		hub.wantPushes()
		hub.agents.set(func() { hub.agents.away = false })
		hub.sleep(time.Hour)
		hub.wantOver(job.ID, "failures", 6)
		hub.wantPushes(overAfterFailures)
		hub.restart(time.Minute)
		hub.sleep(3 * time.Hour)
		hub.wantPushes()
		if sent := len(hub.agents.texts()); sent != 6 {
			t.Fatalf("the prompt went out %d times", sent)
		}
	})
}

func TestAScheduleThatIsTurnedOnAgainBeginsAnew(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		job := hub.create(often("30 * * * *", newPrompt(nil), nil))
		hub.nextRuns(core.PromptFailed, 3)
		hub.wantPushes(overAfterFailures)
		hub.change(job.ID, map[string]any{"enabled": true})
		hub.wantNext(hub.wantOver(job.ID, "", 0), "2026-07-01T23:30:00Z")
		hub.nextRuns(core.PromptFailed, 2)
		hub.wantOver(job.ID, "", 2)
		hub.nextRuns(core.PromptFailed, 1)
		hub.wantOver(job.ID, "failures", 3)
	})
}

func TestTheLimitsOfAScheduleCanBeChanged(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		job := hub.create(often("30 * * * *", newPrompt(nil), map[string]any{"mostRuns": 5}))
		hub.nextRuns(core.PromptFinished, 2)
		response := hub.api.Patch("/jobs/"+job.ID, map[string]any{"limits": map[string]any{"mostRuns": 2}})
		coretest.WantStatus(t, response.Code, http.StatusUnprocessableEntity)
		if changed := hub.change(job.ID, map[string]any{"limits": map[string]any{"mostRuns": 3}}); changed.RunsMade != 2 || *changed.Limits.MostRuns != 3 {
			t.Fatalf("the job is %+v", changed)
		}
		if changed := hub.change(job.ID, map[string]any{"limits": map[string]any{}}); changed.Limits != nil {
			t.Fatalf("the limits are %+v", changed.Limits)
		}
		hub.nextRuns(core.PromptFinished, 2)
		hub.wantOver(job.ID, "", 4)
	})
}

func TestARunByHandCountsForNoLimit(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		hub.agents.set(func() { hub.agents.result = core.PromptFailed })
		job := hub.create(often("0 7 * * *", newPrompt(nil), map[string]any{"mostRuns": 1}))
		for range 3 {
			hub.runNow(job.ID)
			hub.sleep(time.Minute)
		}
		hub.wantOver(job.ID, "", 0)
		hub.wantPushes()
	})
}

func TestAScheduleEndsWithItsSession(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		job := hub.create(often("30 * * * *", sessionPrompt(), nil))
		hub.agents.set(func() { hub.agents.gone = true })
		hub.sleep(3 * time.Hour)
		hub.wantOver(job.ID, "gone", 0)
		hub.wantRun(job.ID, "failed", "the session was deleted")
		hub.wantPushes("Tidy up: Its session was deleted, so no prompt is sent any more")
	})
}
