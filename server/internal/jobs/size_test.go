package jobs

import (
	"testing"

	"github.com/xicko/tsynapse/server/internal/jobs/store"
)

func TestAHealthCheckEveryMinuteTakesTheRoomOfAFewPages(t *testing.T) {
	t.Parallel()
	const (
		minutes   = 1000
		vacuumed  = 200
		mostBytes = 400_000
	)
	hub := newHarness(t, "2026-01-05T00:00:10Z")
	hub.service = New(hub.dependencies, nil)
	job, err := hub.service.queries.CreateJob(t.Context(), store.CreateJobParams{
		Name: "Shop", Kind: "health_check", Schedule: "* * * * *", Parameters: []byte("{}"), Enabled: true, At: hub.dependencies.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}
	for minute := range minutes {
		result := outcome{message: "answered 200 OK"}
		if minute%500 < 5 {
			result = outcome{message: "no answer within 10s", failed: true}
		}
		_, run, err := hub.service.begin(t.Context(), startRequest{jobID: job.ID, cause: cause{trigger: triggerSchedule}})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := hub.service.finish(t.Context(), job, run.ID, result); err != nil {
			t.Fatal(err)
		}
		if minute%vacuumed == 0 {
			hub.execute("VACUUM job_runs")
		}
	}
	var rows, runs, size int64
	err = hub.dependencies.Database.QueryRow(t.Context(),
		"SELECT count(*), sum(run_count), pg_total_relation_size('job_runs') FROM job_runs").Scan(&rows, &runs, &size)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d runs are %d rows and %d bytes with the index", runs, rows, size)
	if runs != minutes || rows > newestRuns+10 || size > mostBytes {
		t.Fatalf("%d runs are %d rows and %d bytes, want %d runs in at most %d rows and %d bytes",
			runs, rows, size, minutes, newestRuns+10, mostBytes)
	}
}
