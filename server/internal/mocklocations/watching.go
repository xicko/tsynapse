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
	if row.WhileHeld {
		isHeld, err := s.held.Holds(ctx, *row.SessionID, row.DeviceID)
		if err != nil || !isHeld {
			return err == nil, err
		}
	}
	user, err := s.users.PhoneUser(ctx, *row.SessionID)
	if errors.Is(err, core.ErrNotFound) {
		return true, nil
	}
	return err == nil && !user.IsActive, err
}

func (s *Service) settleOne(ctx context.Context, deviceID string, seen int64, isOver bool) (store.MockLocation, error) {
	hasLostItsSession := false
	settled, err := s.alter(ctx, deviceID, func(row *store.MockLocation, now time.Time) error {
		switch {
		case !isGoing(*row):
		case !now.Before(row.EndsAt):
			stopAt(row, now)
			if !now.Before(row.MayLastUntil) {
				row.PhoneRevision = row.Revision
			}
		case isOver && row.Revision == seen:
			stopAt(row, now)
			hasLostItsSession = true
		case row.State == stateAsked && now.Sub(row.AskedAt) >= answersWithin:
			row.State, row.Problem = stateFailed, problemNoAnswer
		}
		return nil
	})
	if hasLostItsSession {
		s.record(ctx, stopAction, deviceID, err)
	}
	return settled, err
}

func (s *Service) EndOfSession(ctx context.Context, sessionID uuid.UUID, deviceID string) {
	_, hasEnded, err := s.end(ctx, deviceID, startedIn(sessionID))
	if hasEnded || err != nil {
		s.record(ctx, stopAction, deviceID, err)
	}
	if err != nil {
		s.dependencies.Logger.Error("end the mock location of an agent", "device", deviceID, "error", err)
	}
}

func (s *Service) allow(ctx context.Context, asked store.MockLocation) {
	s.allowing.Go(func() {
		ctx := context.WithoutCancel(ctx)
		problem := s.allowOverADB(ctx, asked.DeviceID)
		_, err := s.alter(ctx, asked.DeviceID, func(row *store.MockLocation, now time.Time) error {
			switch {
			case row.FirstRevision != asked.FirstRevision || row.State != stateAsked:
			case problem != nil:
				row.State, row.Problem = stateFailed, problemNotAllowed
			default:
				row.Revision++
				row.AskedAt = now
				s.allowed[row.DeviceID] = allowance{startedWith: row.FirstRevision, askedWith: row.Revision}
			}
			return nil
		})
		if err != nil {
			s.dependencies.Logger.Error("ask a phone again for its mock location", "device", asked.DeviceID, "error", err)
		}
	})
}

func (s *Service) allowOverADB(ctx context.Context, deviceID string) error {
	ctx, cancel := context.WithTimeout(ctx, longestAllowed)
	defer cancel()
	problem := s.allower.AllowMockLocation(ctx, deviceID)
	s.record(ctx, allowAction, deviceID, problem)
	if problem != nil {
		s.dependencies.Logger.Info("a phone does not let tsynapse set a mock location", "device", deviceID, "error", problem)
	}
	return problem
}
