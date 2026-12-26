package jobs

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
)

func (h *harness) loseDatabase() {
	h.t.Helper()
	h.execute("ALTER TABLE jobs RENAME TO jobs_away")
}

func (h *harness) restoreDatabase() {
	h.t.Helper()
	h.execute("ALTER TABLE jobs_away RENAME TO jobs")
}

func TestADueJobStartsOnceTheDatabaseIsBack(t *testing.T) {
	cases := map[string]struct {
		schedule string
		back     string
		want     []string
		next     string
	}{
		"after two seconds": {
			"0 12 * * *", "2026-01-05T12:00:02Z", []string{"2026-01-05T12:00:03Z"}, "2026-01-06T12:00:00Z",
		},
		"once for all the times it missed": {
			"0-3 12 * * *", "2026-01-05T12:03:30Z", []string{"2026-01-05T12:04:03Z"}, "2026-01-06T12:00:00Z",
		},
		"not when it is much too late": {
			"0 12 * * *", "2026-01-05T12:05:30Z", []string{}, "2026-01-06T12:00:00Z",
		},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			onFakeClock(t, "2026-01-05T11:59:50Z", func(hub *harness) {
				job := hub.create(reminder("Break", testCase.schedule))
				hub.loseDatabase()
				hub.sleepUntil(testCase.back)
				hub.restoreDatabase()
				hub.sleepUntil("2026-01-05T12:30:00Z")
				hub.wantStarts(job.ID, testCase.want...)
				hub.wantNext(hub.read(job.ID), testCase.next)
				hub.runNow(job.ID)
			})
		})
	}
}

func TestADueJobDoesNotStartAfterTheClockMovedFar(t *testing.T) {
	for name, shift := range map[string]time.Duration{"ahead": 8 * time.Hour, "back": -48 * time.Hour} {
		t.Run(name, func(t *testing.T) {
			onFakeClock(t, "2026-01-05T11:59:50Z", func(hub *harness) {
				job := hub.create(reminder("Break", "0 12 * * *"))
				hub.loseDatabase()
				hub.sleepUntil("2026-01-05T12:00:02Z")
				hub.jump(shift)
				hub.restoreDatabase()
				hub.sleep(time.Hour)
				hub.wantStarts(job.ID)
			})
		})
	}
}

func TestAJobChangedWhileItsStartWaitsIsReadAgain(t *testing.T) {
	onFakeClock(t, "2026-01-05T11:59:50Z", func(hub *harness) {
		job := hub.create(reminder("Break", "0 12 * * *"))
		hub.loseDatabase()
		hub.sleepUntil("2026-01-05T12:00:20Z")
		hub.restoreDatabase()
		hub.change(job.ID, map[string]any{"enabled": false})
		hub.sleepUntil("2026-01-05T12:00:40Z")
		hub.wantStarts(job.ID)
		hub.runNow(job.ID)
	})
}

func TestAChangeAppliesSoonAfterTheDatabaseIsBack(t *testing.T) {
	onFakeClock(t, "2026-01-05T12:00:10Z", func(hub *harness) {
		job := hub.create(reminder("Break", "0 18 * * *"))
		hub.loseDatabase()
		hub.service.announceChange(uuid.MustParse(job.ID))
		hub.sleep(time.Second)
		hub.restoreDatabase()
		hub.execute("UPDATE jobs SET schedule = '1 12 * * *'")
		hub.sleepUntil("2026-01-05T12:05:00Z")
		hub.wantStarts(job.ID, "2026-01-05T12:01:00Z")
	})
}

func TestStoppingDoesNotWaitForAStart(t *testing.T) {
	onFakeClock(t, "2026-01-05T11:59:50Z", func(hub *harness) {
		job := hub.create(reminder("Break", "0 12 * * *"))
		hub.loseDatabase()
		hub.sleepUntil("2026-01-05T12:00:20Z")
		before := time.Now()
		hub.stop()
		if waited := time.Since(before); waited != 0 {
			t.Fatalf("Run() ended after %s", waited)
		}
		hub.restoreDatabase()
		hub.wantStarts(job.ID)
	})
}

func TestARunStartedByHandFailsAtOnceWithoutADatabase(t *testing.T) {
	onFakeClock(t, "2026-01-05T12:00:10Z", func(hub *harness) {
		job := hub.create(reminder("Break", "0 18 * * *"))
		hub.loseDatabase()
		before := time.Now()
		hub.wantRunRefused(job.ID, http.StatusInternalServerError)
		if waited := time.Since(before); waited != 0 {
			t.Fatalf("the answer came after %s", waited)
		}
		hub.restoreDatabase()
		hub.sleep(time.Hour)
		hub.wantStarts(job.ID)
	})
}

func TestTheHubStaysWhenItsFirstQuestionFails(t *testing.T) {
	onFakeClock(t, "2026-01-05T12:00:10Z", func(hub *harness) {
		job := hub.create(reminder("Break", "* * * * *"))
		hub.stop()
		hub.execute("INSERT INTO job_runs (job_id, trigger, status) VALUES ($1, 'schedule', 'running')", job.ID)
		hub.loseDatabase()
		hub.start()
		hub.sleepUntil("2026-01-05T12:00:33Z")
		hub.restoreDatabase()
		hub.sleepUntil("2026-01-05T12:01:00Z")
		runs := hub.runs(job.ID)
		if len(runs) != 2 || runs[0].Status != "succeeded" || runs[1].Status != "failed" || runs[1].Message != stoppedMessage {
			t.Fatalf("unexpected runs %+v", runs)
		}
	})
}
