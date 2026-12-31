package mocklocations

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/mocklocations/store"
)

const (
	looksAgain     = 15 * time.Second
	longestAllowed = 45 * time.Second
)

func (s *Service) Run(ctx context.Context) error {
	defer s.allowing.Wait()
	for {
		wait, err := s.settle(ctx)
		if err != nil && ctx.Err() == nil {
			s.dependencies.Logger.Error("end mock locations that are over", "error", err)
			wait = looksAgain
		}
		timer := time.NewTimer(wait)
		if wait == 0 {
			timer.Stop()
		}
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil
		case <-s.changed:
			timer.Stop()
		case <-timer.C:
		}
	}
}

func (s *Service) settle(ctx context.Context) (wait time.Duration, err error) {
	rows, err := s.queries.ListMockLocations(ctx)
	if err != nil {
		return 0, fmt.Errorf("list the mock locations: %w", err)
	}
	for _, row := range rows {
		isOver, err := s.isOver(ctx, row)
		if err != nil {
			return 0, err
		}
		settled, err := s.settleOne(ctx, row.DeviceID, row.Revision, isOver)
		if err != nil {
			return 0, err
		}
		if !isGoing(settled) {
			continue
		}
		next := looksAgain
		for _, at := range dueTimes(settled) {
			next = min(next, max(clock.Until(at), time.Second/10))
		}
		if wait == 0 || next < wait {
			wait = next
		}
	}
	return wait, nil
}

func dueTimes(row store.MockLocation) []time.Time {
	if row.State == stateAsked {
		return []time.Time{row.EndsAt, row.AskedAt.Add(answersWithin)}
	}
	return []time.Time{row.EndsAt}
}

func (s *Service) isOver(ctx context.Context, row store.MockLocation) (bool, error) {
	if row.SessionID == nil {
		return false, nil
	}
	user, err := s.users.PhoneUser(ctx, *row.SessionID)
	if errors.Is(err, core.ErrNotFound) {
		return true, nil
	}
	return err == nil && !user.IsActive, err
}

func (s *Service) settleOne(ctx context.Context, deviceID string, seen int64, isOver bool) (store.MockLocation, error) {
	return s.alter(ctx, deviceID, func(row *store.MockLocation, now time.Time) error {
		switch {
		case !isGoing(*row):
		case !now.Before(row.EndsAt):
			stopAt(row, now)
			row.PhoneRevision = row.Revision
		case isOver && row.Revision == seen:
			stopAt(row, now)
		case row.State == stateAsked && now.Sub(row.AskedAt) >= answersWithin:
			row.State, row.Problem = stateFailed, problemNoAnswer
		}
		return nil
	})
}

func (s *Service) EndOfSession(ctx context.Context, sessionID uuid.UUID, deviceID string) {
	if _, _, err := s.end(ctx, deviceID, startedIn(sessionID)); err != nil {
		s.dependencies.Logger.Error("end the mock location of an agent", "device", deviceID, "error", err)
	}
}

func (s *Service) allow(ctx context.Context, row store.MockLocation) {
	s.allowing.Go(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), longestAllowed)
		defer cancel()
		problem := s.allower.AllowMockLocation(ctx, row.DeviceID)
		if problem != nil {
			s.dependencies.Logger.Info("a phone does not let tsynapse set a mock location", "device", row.DeviceID, "error", problem)
		}
		_, err := s.alter(context.WithoutCancel(ctx), row.DeviceID, func(now *store.MockLocation, at time.Time) error {
			switch {
			case now.Revision != row.Revision || now.State != stateAsked:
			case problem != nil:
				now.State, now.Problem = stateFailed, problemNotAllowed
			default:
				now.Revision++
				now.AskedAt = at
			}
			return nil
		})
		if err != nil {
			s.dependencies.Logger.Error("ask a phone again for its mock location", "device", row.DeviceID, "error", err)
		}
	})
}
