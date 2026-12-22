package jobs

import (
	"errors"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
)

func TestRunNow(t *testing.T) {
	onFakeClock(t, "2026-01-05T12:00:10Z", func(hub *harness) {
		job := hub.create(reminder("Break", "0 18 * * *"))
		hub.change(job.ID, map[string]any{"enabled": false})
		hub.events.take()

		started := hub.runNow(job.ID)
		if started.Status != "running" || started.Trigger != "manual" || started.FinishedAt != nil {
			t.Fatalf("unexpected run %+v", started)
		}
		synctest.Wait()
		hub.wantPushes("Break: Stand up")
		if got := hub.events.take(); !slices.Equal(got, []published{{events.JobUpdated, job.ID}}) {
			t.Fatalf("published %v", got)
		}
		last := hub.read(job.ID).LastRun
		if last == nil || last.ID != started.ID || last.Status != "succeeded" || last.FinishedAt == nil {
			t.Fatalf("lastRun = %+v", last)
		}
	})
}

func TestRunsOfOneJobNeverOverlap(t *testing.T) {
	onFakeClock(t, "2026-01-05T11:59:55Z", func(hub *harness) {
		hub.site.slowDown(8 * time.Second)
		job := hub.create(healthCheck("* * * * *"))
		other := hub.create(reminder("Break", "0 12 * * *"))

		hub.runNow(job.ID)
		hub.wantRunRefused(job.ID, http.StatusConflict)
		hub.sleepUntil("2026-01-05T12:00:01Z")
		hub.wantRunRefused(job.ID, http.StatusConflict)
		hub.wantStarts(job.ID, "2026-01-05T11:59:55Z")
		hub.wantStarts(other.ID, "2026-01-05T12:00:00Z")

		hub.sleepUntil("2026-01-05T12:00:03Z")
		hub.runNow(job.ID)
		hub.sleepUntil("2026-01-05T12:01:00Z")
		hub.wantRunRefused(job.ID, http.StatusConflict)
		hub.wantStarts(job.ID, "2026-01-05T11:59:55Z", "2026-01-05T12:00:03Z", "2026-01-05T12:01:00Z")
	})
}

func TestOnlyOneOfManySimultaneousRequestsStartsARun(t *testing.T) {
	onFakeClock(t, "2026-01-05T12:00:10Z", func(hub *harness) {
		hub.site.slowDown(5 * time.Second)
		job := hub.create(healthCheck("0 18 * * *"))
		statuses := make([]int, 12)
		var requests sync.WaitGroup
		for index := range statuses {
			requests.Go(func() { statuses[index] = hub.api.Post("/jobs/" + job.ID + "/runs").Code })
		}
		requests.Wait()
		slices.Sort(statuses)
		want := append([]int{http.StatusAccepted}, slices.Repeat([]int{http.StatusConflict}, len(statuses)-1)...)
		if !slices.Equal(statuses, want) {
			t.Fatalf("statuses = %v", statuses)
		}
		hub.sleep(time.Minute)
		visits, _ := hub.site.counts()
		if runs := hub.runs(job.ID); len(runs) != 1 || visits != 1 {
			t.Fatalf("%d runs, %d visits", len(runs), visits)
		}
	})
}

func TestARunInterruptedByACrashFails(t *testing.T) {
	onFakeClock(t, "2026-01-05T12:00:10Z", func(hub *harness) {
		job := hub.create(healthCheck("* * * * *"))
		untouched := hub.create(reminder("Break", "0 12 * * *"))
		hub.sleepUntil("2026-01-05T12:01:00Z")
		hub.stop()
		hub.execute("INSERT INTO job_runs (job_id, trigger, status, started_at) VALUES ($1, 'schedule', 'running', $2)",
			job.ID, parseTime(t, "2026-01-05T12:02:00Z"))
		hub.sleepUntil("2026-01-05T12:10:30Z")
		hub.events.take()

		hub.start()
		if got := hub.events.take(); !slices.Equal(got, []published{{events.JobUpdated, job.ID}}) {
			t.Fatalf("published %v", got)
		}
		runs := hub.runs(job.ID)
		if len(runs) != 2 || runs[0].Status != "failed" || runs[0].Message != stoppedMessage || runs[1].Status != "succeeded" {
			t.Fatalf("unexpected runs %+v", runs)
		}
		if finished := runs[0].FinishedAt; finished == nil || finished.Format(time.RFC3339) != "2026-01-05T12:10:30Z" {
			t.Fatalf("finishedAt = %v", finished)
		}
		if runs := hub.runs(untouched.ID); len(runs) != 0 {
			t.Fatalf("unexpected runs %+v", runs)
		}

		hub.sleepUntil("2026-01-05T12:11:00Z")
		if last := hub.read(job.ID).LastRun; last.Status != "succeeded" {
			t.Fatalf("the job did not run again: %+v", last)
		}
		hub.wantPushes()
	})
}

func TestALostRunDoesNotBlockTheJob(t *testing.T) {
	onFakeClock(t, "2026-01-05T12:00:10Z", func(hub *harness) {
		job := hub.create(reminder("Break", "* * * * *"))
		hub.execute("INSERT INTO job_runs (job_id, trigger, status) VALUES ($1, 'schedule', 'running')", job.ID)
		hub.sleepUntil("2026-01-05T12:01:00Z")
		runs := hub.runs(job.ID)
		if len(runs) != 2 || runs[0].Status != "succeeded" || runs[1].Status != "failed" || runs[1].Message != lostMessage {
			t.Fatalf("unexpected runs %+v", runs)
		}
	})
}

func TestStoppingEndsTheRunsInProgress(t *testing.T) {
	onFakeClock(t, "2026-01-05T12:00:10Z", func(hub *harness) {
		job := hub.create(healthCheck("* * * * *"))
		hub.sleepUntil("2026-01-05T12:01:00Z")
		hub.site.slowDown(9 * time.Second)
		hub.site.set(false, "answered 503 Service Unavailable")
		hub.sleepUntil("2026-01-05T12:02:01Z")
		hub.stop()

		last := hub.read(job.ID).LastRun
		if last.Status != "failed" || last.Message != stoppedMessage || last.FinishedAt == nil {
			t.Fatalf("lastRun = %+v", last)
		}
		hub.wantPushes()
		hub.wantRunRefused(job.ID, http.StatusServiceUnavailable)
	})
}

func TestDeletingAJobStopsItsRun(t *testing.T) {
	onFakeClock(t, "2026-01-05T12:00:10Z", func(hub *harness) {
		job := hub.create(healthCheck("* * * * *"))
		hub.sleepUntil("2026-01-05T12:01:00Z")
		hub.site.slowDown(9 * time.Second)
		hub.site.set(false, "answered 503 Service Unavailable")
		hub.runNow(job.ID)
		hub.events.take()
		hub.remove(job.ID)
		if hub.site.aborted != 1 {
			t.Fatal("the check went on")
		}
		if got := hub.events.take(); !slices.Equal(got, []published{{events.JobUpdated, job.ID}}) {
			t.Fatalf("published %v", got)
		}
		hub.sleep(time.Hour)
		hub.wantPushes()
		coretest.WantStatus(t, hub.api.Get("/jobs/"+job.ID+"/runs").Code, http.StatusNotFound)
		hub.wantRunRefused(job.ID, http.StatusNotFound)
	})
}

func TestOnlyTheLastRunsAreKept(t *testing.T) {
	onFakeClock(t, "2026-01-05T00:00:10Z", func(hub *harness) {
		other := hub.create(reminder("Early", "1 0 5 1 *"))
		job := hub.create(reminder("Break", "* * * * *"))
		hub.sleepUntil("2026-01-05T03:25:30Z")

		var runs []JobRun
		for cursor := ""; ; {
			response := hub.api.Get("/jobs/" + job.ID + "/runs?limit=90&cursor=" + cursor)
			coretest.WantStatus(t, response.Code, http.StatusOK)
			page := coretest.Decode[core.Page[JobRun]](t, response.Body.Bytes())
			runs = append(runs, page.Items...)
			if cursor = page.NextCursor; cursor == "" {
				break
			}
		}
		if len(runs) != keptRuns {
			t.Fatalf("kept %d runs, want %d", len(runs), keptRuns)
		}
		for index, run := range runs {
			want := parseTime(t, "2026-01-05T03:25:00Z").Add(-time.Duration(index) * time.Minute)
			if !run.StartedAt.Equal(want) {
				t.Fatalf("run %d started at %s, want %s", index, run.StartedAt, want)
			}
		}
		hub.wantStarts(other.ID, "2026-01-05T00:01:00Z")
	})
}

func TestAPushThatFailsFailsTheRun(t *testing.T) {
	onFakeClock(t, "2026-01-05T12:00:10Z", func(hub *harness) {
		job := hub.create(reminder("Break", "* * * * *"))
		hub.push.failWith(errors.New("secret detail"))
		hub.sleepUntil("2026-01-05T12:01:00Z")
		if last := hub.read(job.ID).LastRun; last.Status != "failed" || last.Message != unsentMessage {
			t.Fatalf("lastRun = %+v", last)
		}
		hub.push.failWith(nil)
		hub.sleepUntil("2026-01-05T12:02:00Z")
		if last := hub.read(job.ID).LastRun; last.Status != "succeeded" {
			t.Fatalf("lastRun = %+v", last)
		}
	})
}

func TestAPushThatNeverEndsFailsTheRun(t *testing.T) {
	onFakeClock(t, "2026-01-05T12:00:10Z", func(hub *harness) {
		job := hub.create(reminder("Break", "0 18 * * *"))
		hub.push.getStuck()
		started := hub.runNow(job.ID)
		hub.sleep(time.Minute)
		last := hub.read(job.ID).LastRun
		if last.Status != statusFailed || last.Message != unsentMessage || last.FinishedAt.Sub(started.StartedAt) != pushTimeout {
			t.Fatalf("lastRun = %+v", last)
		}
	})
}

func TestAResultIsStoredOnceTheDatabaseIsBack(t *testing.T) {
	onFakeClock(t, "2026-01-05T12:00:10Z", func(hub *harness) {
		hub.site.slowDown(5 * time.Second)
		job := hub.create(healthCheck("1 12 * * *"))
		hub.sleepUntil("2026-01-05T12:01:01Z")
		hub.execute("ALTER TABLE job_runs RENAME TO job_runs_away")
		hub.sleepUntil("2026-01-05T12:03:30Z")
		hub.execute("ALTER TABLE job_runs_away RENAME TO job_runs")
		hub.sleepUntil("2026-01-05T12:05:00Z")
		if last := hub.read(job.ID).LastRun; last.Status != "succeeded" || last.Message != "answered 200 OK" {
			t.Fatalf("lastRun = %+v", last)
		}
		hub.runNow(job.ID)
	})
}

func TestStoppingDoesNotWaitForAMissingDatabase(t *testing.T) {
	onFakeClock(t, "2026-01-05T12:00:10Z", func(hub *harness) {
		hub.site.slowDown(5 * time.Second)
		job := hub.create(healthCheck("1 12 * * *"))
		hub.sleepUntil("2026-01-05T12:01:01Z")
		hub.execute("ALTER TABLE job_runs RENAME TO job_runs_away")
		hub.sleepUntil("2026-01-05T12:01:30Z")
		hub.stop()
		hub.execute("ALTER TABLE job_runs_away RENAME TO job_runs")
		hub.start()
		if last := hub.read(job.ID).LastRun; last.Status != "failed" || last.Message != stoppedMessage {
			t.Fatalf("lastRun = %+v", last)
		}
	})
}

func TestDayCount(t *testing.T) {
	cases := map[string]struct {
		since   string
		message string
		zone    string
		want    string
	}{
		"with words":                {"2025-12-31", "days since we moved", "UTC", "Move: 5 days since we moved"},
		"without words":             {"2025-12-31", "", "UTC", "Move: 5 days since 2025-12-31"},
		"one day":                   {"2026-01-04", "", "UTC", "Move: 1 day since 2026-01-04"},
		"today":                     {"2026-01-05", "", "UTC", "Move: 0 days since 2026-01-05"},
		"already tomorrow in Tokyo": {"2026-01-04", "days", "Asia/Tokyo", "Move: 2 days"},
		"across daylight saving":    {"2025-07-05", "days", "America/New_York", "Move: 184 days"},
		"centuries":                 {"1500-01-05", "days", "UTC", "Move: 192118 days"},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			onFakeClock(t, "2026-01-05T16:00:30Z", func(hub *harness) {
				parameters := map[string]any{"since": testCase.since}
				if testCase.message != "" {
					parameters["message"] = testCase.message
				}
				job := hub.create(map[string]any{
					"name": "Move", "kind": "day_count", "schedule": "* * * * *",
					"timeZone": testCase.zone, "parameters": parameters,
				})
				hub.sleep(30 * time.Second)
				hub.wantPushes(testCase.want)
				if last := hub.read(job.ID).LastRun; "Move: "+last.Message != testCase.want {
					t.Fatalf("lastRun = %+v", last)
				}
			})
		})
	}
}

func TestPrintable(t *testing.T) {
	t.Parallel()
	if got := printable("a\x00b\nc\xffd é"); got != "abcd é" {
		t.Fatalf("printable() = %q", got)
	}
	if got := printable(strings.Repeat("é", messageLimit+1)); got != strings.Repeat("é", messageLimit) {
		t.Fatalf("printable() kept %d bytes", len(got))
	}
}
