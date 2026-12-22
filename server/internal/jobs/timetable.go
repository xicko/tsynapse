package jobs

import (
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/jobs/cron"
)

type timing struct {
	jobID    uuid.UUID
	schedule cron.Schedule
	location *time.Location
}

func newTiming(jobID uuid.UUID, expression, zone string) (timing, error) {
	schedule, err := cron.Parse(expression)
	if err != nil {
		return timing{}, err
	}
	location, err := loadZone(zone)
	if err != nil {
		return timing{}, err
	}
	return timing{jobID: jobID, schedule: schedule, location: location}, nil
}

func (t timing) next(after time.Time) time.Time {
	return t.schedule.Next(after, t.location).UTC()
}

type timetable []timing

func (t timetable) wait(handled, now time.Time, longest time.Duration) time.Duration {
	shortest := longest
	for _, entry := range t {
		shortest = min(shortest, entry.next(handled).Sub(now))
	}
	return max(shortest, 0)
}

func (t timetable) due(handled, now time.Time) []uuid.UUID {
	var jobIDs []uuid.UUID
	for _, entry := range t {
		if !entry.next(handled).After(now) {
			jobIDs = append(jobIDs, entry.jobID)
		}
	}
	return jobIDs
}
