package jobs

import (
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

func TestAScheduledJobRuns(t *testing.T) {
	onFakeClock(t, "2026-01-05T08:59:30Z", func(hub *harness) {
		job := hub.create(reminder("Break", "0 9 * * *"))
		hub.wantNext(job, "2026-01-05T09:00:00Z")

		hub.sleep(29 * time.Second)
		hub.wantPushes()
		hub.sleep(time.Second)
		hub.wantPushes("Break: Stand up")
		hub.wantNext(hub.read(job.ID), "2026-01-06T09:00:00Z")

		hub.sleepUntil("2026-01-06T09:00:00Z")
		hub.wantPushes("Break: Stand up")
		hub.wantStarts(job.ID, "2026-01-05T09:00:00Z", "2026-01-06T09:00:00Z")
		for _, run := range hub.runs(job.ID) {
			if run.Trigger != "schedule" || run.Status != "succeeded" || run.FinishedAt == nil {
				t.Fatalf("unexpected run %+v", run)
			}
		}
	})
}

func TestJobsFollowDaylightSaving(t *testing.T) {
	cases := map[string]struct {
		schedule string
		start    string
		until    string
		want     []string
		next     string
	}{
		"the clock jumps over the time": {
			"30 2 * * *", "2026-03-08T06:55:00Z", "2026-03-08T07:35:00Z",
			[]string{"2026-03-08T07:00:00Z"}, "2026-03-09T06:30:00Z",
		},
		"the clock repeats the time": {
			"30 1 * * *", "2026-11-01T05:25:00Z", "2026-11-01T06:35:00Z",
			[]string{"2026-11-01T05:30:00Z"}, "2026-11-02T06:30:00Z",
		},
		"every hour through the repeated hour": {
			"30 * * * *", "2026-11-01T05:25:00Z", "2026-11-01T06:35:00Z",
			[]string{"2026-11-01T05:30:00Z", "2026-11-01T06:30:00Z"}, "2026-11-01T07:30:00Z",
		},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			onFakeClock(t, testCase.start, func(hub *harness) {
				body := reminder("Break", testCase.schedule)
				body["timeZone"] = "America/New_York"
				job := hub.create(body)
				hub.sleepUntil(testCase.until)
				hub.wantStarts(job.ID, testCase.want...)
				hub.wantNext(hub.read(job.ID), testCase.next)
			})
		})
	}
}

func TestChangesApplyAtOnce(t *testing.T) {
	onFakeClock(t, "2026-01-05T12:00:10Z", func(hub *harness) {
		job := hub.create(reminder("Break", "0 18 * * *"))
		hub.sleepUntil("2026-01-05T12:05:10Z")
		hub.wantStarts(job.ID)

		changed := hub.change(job.ID, map[string]any{"schedule": "6 12 * * *"})
		hub.wantNext(changed, "2026-01-05T12:06:00Z")
		hub.sleepUntil("2026-01-05T12:06:00Z")
		hub.wantStarts(job.ID, "2026-01-05T12:06:00Z")

		hub.change(job.ID, map[string]any{"schedule": "7 13 * * *", "timeZone": "Europe/Paris"})
		hub.change(job.ID, map[string]any{"parameters": map[string]any{"message": "Drink water"}})
		hub.push.take()
		hub.sleepUntil("2026-01-05T12:07:00Z")
		hub.wantPushes("Break: Drink water")

		disabled := hub.change(job.ID, map[string]any{"schedule": "* * * * *", "enabled": false})
		if disabled.Enabled || disabled.NextRunAt != nil {
			t.Fatalf("a disabled job has a next run %+v", disabled)
		}
		hub.sleepUntil("2026-01-05T12:20:30Z")
		hub.wantPushes()

		hub.change(job.ID, map[string]any{"enabled": true})
		hub.wantPushes()
		hub.sleepUntil("2026-01-05T12:21:00Z")
		hub.wantPushes("Break: Drink water")

		hub.remove(job.ID)
		hub.sleepUntil("2026-01-05T12:30:00Z")
		hub.wantPushes()
	})
}

func TestAJobCreatedAfterItsTimeWaitsForTheNextOne(t *testing.T) {
	onFakeClock(t, "2026-01-05T11:59:50Z", func(hub *harness) {
		hub.sleepUntil("2026-01-05T12:00:20Z")
		job := hub.create(reminder("Break", "0 12 * * *"))
		hub.sleep(time.Minute)
		hub.wantStarts(job.ID)
		hub.wantNext(job, "2026-01-06T12:00:00Z")
	})
}

func TestAShortRestartSwallowsNoTime(t *testing.T) {
	for name, testCase := range map[string]struct {
		madeAt, stopsAt, startsAt string
		want                      []string
	}{
		"a restart over the time runs it late": {
			"08:00:00", "08:59:50", "09:01:00", []string{"2026-01-05T09:01:00Z", "2026-01-05T10:00:00Z"},
		},
		"a long time away skips it": {
			"08:00:00", "08:59:50", "09:05:01", []string{"2026-01-05T10:00:00Z"},
		},
		"what ran before the restart does not run again": {
			"08:00:00", "09:00:10", "09:01:00", []string{"2026-01-05T09:00:00Z", "2026-01-05T10:00:00Z"},
		},
		"what was made after the time does not run": {
			"09:00:30", "09:00:40", "09:01:00", []string{"2026-01-05T10:00:00Z"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			onFakeClock(t, "2026-01-05T07:59:00Z", func(hub *harness) {
				hub.sleepUntil("2026-01-05T" + testCase.madeAt + "Z")
				job := hub.create(reminder("Break", "0 9,10 * * *"))
				hub.sleepUntil("2026-01-05T" + testCase.stopsAt + "Z")
				hub.stop()
				hub.sleepUntil("2026-01-05T" + testCase.startsAt + "Z")
				hub.start()
				hub.sleepUntil("2026-01-05T10:00:00Z")
				hub.wantStarts(job.ID, testCase.want...)
			})
		})
	}
}

func TestTheSystemClockMoves(t *testing.T) {
	cases := map[string]struct {
		shift time.Duration
		until string
		want  []string
	}{
		"a few minutes ahead runs once, late": {
			3 * time.Minute, "2026-01-05T09:10:00Z", []string{"2026-01-05T09:02:20Z"},
		},
		"hours ahead skips what was missed": {
			25 * time.Hour, "2026-01-06T10:05:00Z", []string{},
		},
		"days back keeps running": {
			-48 * time.Hour, "2026-01-03T09:05:00Z", []string{"2026-01-03T09:00:00Z"},
		},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			onFakeClock(t, "2026-01-05T08:58:20Z", func(hub *harness) {
				job := hub.create(reminder("Break", "0 9 * * *"))
				hub.jump(testCase.shift)
				hub.sleep(time.Minute)
				hub.sleepUntil(testCase.until)
				hub.wantStarts(job.ID, testCase.want...)
			})
		})
	}
}

func TestASmallStepBackDoesNotRepeatARun(t *testing.T) {
	onFakeClock(t, "2026-01-05T08:59:00Z", func(hub *harness) {
		job := hub.create(reminder("Break", "0 9 * * *"))
		hub.sleepUntil("2026-01-05T09:00:00Z")
		hub.jump(-time.Second)
		hub.change(job.ID, map[string]any{"name": "Pause"})
		hub.sleepUntil("2026-01-05T09:30:00Z")
		if runs := hub.runs(job.ID); len(runs) != 1 {
			t.Fatalf("the job ran %d times", len(runs))
		}
	})
}

func TestTheScheduleFollowsTheSystemClock(t *testing.T) {
	t.Parallel()
	const monotonicReading = "m="
	dependencies := coretest.New(nil).Dependencies
	if now := dependencies.Now(); !strings.Contains(now.String(), monotonicReading) {
		t.Fatalf("%s has no monotonic reading to leave out", now)
	}
	if now := New(dependencies, nil).dependencies.Now(); strings.Contains(now.String(), monotonicReading) {
		t.Fatalf("%s hides a change of the system clock", now)
	}
}

func TestAJobThatCannotBeScheduledDoesNotStopTheOthers(t *testing.T) {
	onFakeClock(t, "2026-01-05T08:59:00Z", func(hub *harness) {
		broken := hub.create(reminder("Broken", "0 9 * * *"))
		hub.execute("UPDATE jobs SET time_zone = 'Mars/Olympus' WHERE id = $1", broken.ID)
		hub.create(reminder("Break", "0 9 * * *"))
		hub.sleepUntil("2026-01-05T09:01:00Z")
		hub.wantPushes("Break: Stand up")
		if job := hub.read(broken.ID); job.NextRunAt != nil {
			t.Fatalf("nextRunAt = %v", job.NextRunAt)
		}
	})
}
