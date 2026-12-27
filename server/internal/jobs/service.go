package jobs

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"
	"tailscale.com/tstime"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/jobs/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
	"github.com/xicko/tsynapse/server/internal/webaddress"
)

const (
	storeTimeout       = 5 * time.Second
	pushTimeout        = 20 * time.Second
	longestWait        = time.Minute
	reloadWait         = 5 * time.Second
	lateLimit          = 5 * time.Minute
	newestRuns         = 50
	keptRuns           = 200
	jobLimit           = 100
	simultaneousChecks = 20
)

type Service struct {
	dependencies core.Dependencies
	queries      *store.Queries
	waker        core.JobWaker
	givers       core.Givers
	probe        func(ctx context.Context, address string) health
	checking     chan struct{}
	active       activeRuns
	live         livePrints
	ask          func(ctx context.Context, nodeID string, request nodelink.TerminalRun, hear func(nodelink.TerminalPart)) (nodelink.TerminalRan, error)
	changed      chan struct{}
	requests     chan startRequest
	stopped      chan struct{}
	prompted     chan struct{}
	returned     chan struct{}
	tell         core.TellMoment
}

func New(dependencies core.Dependencies, waker core.JobWaker) *Service {
	dependencies.Now = wallClock(dependencies.Now)
	service := &Service{
		dependencies: dependencies,
		queries:      store.New(dependencies.Database),
		waker:        waker,
		probe:        newChecker(webaddress.IsRefused, checkTimeout).check,
		checking:     make(chan struct{}, simultaneousChecks),
		active:       activeRuns{cancels: map[uuid.UUID]context.CancelCauseFunc{}},
		live:         livePrints{runs: map[uuid.UUID]*printing{}},
		changed:      make(chan struct{}, 1),
		requests:     make(chan startRequest),
		stopped:      make(chan struct{}),
		prompted:     make(chan struct{}, 1),
		returned:     make(chan struct{}, 1),
		tell:         func(core.Moment) {},
	}
	service.ask = service.askComputer
	return service
}

func wallClock(now func() time.Time) func() time.Time {
	return func() time.Time { return now().Round(0) }
}

func (s *Service) Run(ctx context.Context) error {
	var running sync.WaitGroup
	defer running.Wait()
	defer close(s.stopped)

	s.endInterruptedRuns(ctx)
	running.Go(func() { s.runPrompts(ctx) })
	running.Go(func() { s.runWaits(ctx) })
	var scheduled timetable
	handled := s.dependencies.Now()
	run := func(jobIDs []uuid.UUID) {
		for _, jobID := range jobIDs {
			running.Go(func() { s.execute(ctx, startRequest{cause: cause{trigger: triggerSchedule}, jobID: jobID}) })
		}
	}
	run(s.missedWhileStopped(ctx, handled))
	for {
		var longest time.Duration
		scheduled, longest = s.reload(ctx, scheduled)
		select {
		case <-ctx.Done():
			return nil
		case request := <-s.requests:
			running.Go(func() { s.execute(ctx, request) })
		case <-s.changed:
		case <-time.After(scheduled.wait(handled, s.dependencies.Now(), longest)):
		}

		now := s.dependencies.Now()
		if now.Sub(handled).Abs() > lateLimit {
			handled = now
		}
		run(scheduled.due(handled, now))
		if now.After(handled) {
			handled = now
		}
	}
}

func (s *Service) missedWhileStopped(ctx context.Context, now time.Time) (jobIDs []uuid.UUID) {
	ctx, cancel := context.WithTimeout(ctx, storeTimeout)
	defer cancel()
	rows, err := s.queries.ListEnabledJobsWithLastTime(ctx)
	if err != nil && !errors.Is(err, context.Canceled) {
		s.dependencies.Logger.Error("look for jobs that were due during the restart", "error", err)
	}
	for _, row := range rows {
		entry, err := newTiming(row.ID, row.Schedule, row.TimeZone)
		if err != nil {
			continue
		}
		handled := slices.MaxFunc([]time.Time{row.HandledAt, now.Add(-lateLimit)}, time.Time.Compare)
		wasDue, isDueSoon := !entry.next(handled).After(now), entry.next(now).Sub(now) <= lateLimit
		if wasDue && !isDueSoon {
			jobIDs = append(jobIDs, row.ID)
		}
	}
	return jobIDs
}

func (s *Service) endInterruptedRuns(ctx context.Context) {
	for {
		err := s.failInterruptedRuns(ctx)
		if err == nil || ctx.Err() != nil {
			return
		}
		s.dependencies.Logger.Error("the jobs wait until the runs of the last start are ended", "error", err)
		tstime.Sleep(ctx, reloadWait)
	}
}

func (s *Service) failInterruptedRuns(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, storeTimeout)
	defer cancel()
	jobIDs, err := s.queries.FailRunningRuns(ctx, store.FailRunningRunsParams{
		Message: stoppedMessage,
		At:      s.dependencies.Now(),
	})
	if err != nil {
		return fmt.Errorf("fail the runs that the last stop interrupted: %w", err)
	}
	restored, err := s.queries.EndWaitsOfAnotherDatabase(ctx, store.EndWaitsOfAnotherDatabaseParams{Message: backupWasBrought, At: s.dependencies.Now()})
	if err != nil {
		return fmt.Errorf("end the runs that waited in a restored backup: %w", err)
	}
	for _, jobID := range slices.Concat(jobIDs, restored) {
		s.publish(jobID)
	}
	return nil
}

func (s *Service) reload(ctx context.Context, previous timetable) (current timetable, longest time.Duration) {
	ctx, cancel := context.WithTimeout(ctx, storeTimeout)
	defer cancel()
	rows, err := s.queries.ListEnabledJobs(ctx)
	if err != nil {
		if !errors.Is(err, context.Canceled) {
			s.dependencies.Logger.Error("load the scheduled jobs", "error", err)
		}
		return previous, reloadWait
	}
	loaded := make(timetable, 0, len(rows))
	for _, row := range rows {
		entry, err := newTiming(row.ID, row.Schedule, row.TimeZone)
		if err != nil {
			s.dependencies.Logger.Error("schedule a job", "job", row.ID, "error", err)
			continue
		}
		loaded = append(loaded, entry)
	}
	return loaded, longestWait
}

func (s *Service) announceChange(jobID uuid.UUID) {
	poke.Send(s.changed)
	s.expectPrompts()
	s.publish(jobID)
}

func (s *Service) publish(jobID uuid.UUID) {
	s.dependencies.Events.Publish(events.JobUpdated, events.JobData{JobID: jobID.String()})
}
