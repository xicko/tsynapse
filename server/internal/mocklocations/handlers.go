package mocklocations

import (
	"cmp"
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/mocklocations/store"
)

func (s *Service) list(ctx context.Context, _ *struct{}) (*core.Output[MockLocationList], error) {
	rows, err := s.queries.ListShownMockLocations(ctx, s.now())
	if err != nil {
		return nil, fmt.Errorf("list the mock locations: %w", err)
	}
	list := MockLocationList{Items: make([]MockLocationNote, 0, len(rows))}
	for _, row := range rows {
		list.Items = append(list.Items, MockLocationNote{
			DeviceID: row.DeviceID, State: row.State, Problem: row.Problem, IsPaused: row.IsPaused, EndsAt: row.EndsAt, StartedBy: *starterOf(row),
			IsConfirmed: row.PhoneRevision == row.Revision, MayLastUntil: row.MayLastUntil,
		})
	}
	return &core.Output[MockLocationList]{Body: list}, nil
}

func (s *Service) get(ctx context.Context, input *PathInput) (*core.Output[MockLocation], error) {
	if err := s.phone(ctx, input.DeviceID); err != nil {
		return nil, err
	}
	return s.shown(s.find(ctx, input.DeviceID))
}

func (s *Service) start(ctx context.Context, input *StartInput) (*core.Output[MockLocation], error) {
	caller, _ := identity.FromContext(ctx)
	wanted := wish{
		points: input.Body.Points, metersPerSecond: input.Body.MetersPerSecond, repeat: input.Body.Repeat,
		lasts: time.Duration(input.Body.Minutes) * time.Minute, starter: core.CallerName(ctx, s.dependencies.Devices, caller),
	}
	row, err := s.startFor(ctx, input.DeviceID, wanted)
	s.record(ctx, startAction, input.DeviceID, err)
	return s.shown(row, err)
}

func (s *Service) startFor(ctx context.Context, deviceID string, wanted wish) (store.MockLocation, error) {
	if err := s.canStart(ctx, deviceID); err != nil {
		return store.MockLocation{}, err
	}
	if err := s.needPhoneToStart(ctx, deviceID, wanted); err != nil {
		return store.MockLocation{}, err
	}
	return s.begin(ctx, deviceID, wanted)
}

func (s *Service) change(ctx context.Context, input *ChangeInput) (*core.Output[MockLocation], error) {
	wanted := core.MockLocationChange{MetersPerSecond: input.Body.MetersPerSecond, IsPaused: input.Body.IsPaused}
	if input.Body.Minutes != nil {
		wanted.Lasts = new(time.Duration(*input.Body.Minutes) * time.Minute)
	}
	if wanted == (core.MockLocationChange{}) {
		return nil, errNoChange
	}
	if wanted.Lasts != nil && (wanted.IsPaused != nil || wanted.MetersPerSecond != nil) {
		return nil, errMixed
	}
	if err := s.phone(ctx, input.DeviceID); err != nil {
		return nil, err
	}
	running, err := s.find(ctx, input.DeviceID)
	switch {
	case err != nil:
		return nil, err
	case !isUnderway(running, s.now()):
		return nil, errNoneNow
	}
	if err := s.needPhoneToChange(ctx, running, wanted); err != nil {
		return nil, err
	}
	return s.shown(s.alterRunning(ctx, input.DeviceID, wanted, func(row store.MockLocation) bool { return row.FirstRevision == running.FirstRevision }))
}

func (s *Service) stop(ctx context.Context, input *PathInput) (*core.Output[MockLocation], error) {
	if err := s.phone(ctx, input.DeviceID); err != nil {
		return nil, err
	}
	row, hasEnded, err := s.end(ctx, input.DeviceID, anyone)
	if hasEnded || err != nil {
		s.record(ctx, stopAction, input.DeviceID, err)
	}
	return s.shown(row, err)
}

func (s *Service) report(ctx context.Context, input *ReportInput) (*core.Output[MockLocation], error) {
	if _, err := core.RequireSelf(ctx, input.DeviceID); err != nil {
		return nil, err
	}
	told, asksForHelp, hasEnded := input.Body, false, false
	row, err := s.alter(ctx, input.DeviceID, func(row *store.MockLocation, now time.Time) error {
		if told.Revision > row.Revision || told.Revision < row.PhoneRevision {
			return nil
		}
		row.PhoneRevision = told.Revision
		if !isGoing(*row) || told.Revision < row.FirstRevision {
			return nil
		}
		if told.State == stateStopped {
			stopAt(row, now)
			row.PhoneRevision, hasEnded = row.Revision, true
			return nil
		}
		if !isUnderway(*row, now) {
			return nil
		}
		if told.State == stateRunning {
			row.State = stateRunning
			return nil
		}
		if told.Problem == problemNotAllowed && row.State == stateAsked && !told.HasBegun {
			before := s.allowed[row.DeviceID]
			if before.startedWith != row.FirstRevision {
				s.allowed[row.DeviceID], asksForHelp = allowance{startedWith: row.FirstRevision}, true
				row.State, row.AskedAt = stateAsked, now
				return nil
			}
			if before.askedWith == 0 || told.Revision < before.askedWith {
				return nil
			}
		}
		if told.Problem == problemNotAllowed && (row.State == stateRunning || told.HasBegun) {
			told.Problem = problemTakenAway
		}
		row.State, row.Problem = stateFailed, cmp.Or(told.Problem, problemOther)
		return nil
	})
	if err == nil && asksForHelp {
		s.allow(ctx, row)
	}
	if hasEnded {
		s.record(ctx, stopAction, input.DeviceID, err)
	}
	return s.shown(row, err)
}

func (s *Service) shown(row store.MockLocation, err error) (*core.Output[MockLocation], error) {
	if err != nil {
		return nil, err
	}
	now := s.now()
	shown := MockLocation{
		DeviceID: row.DeviceID, Revision: row.Revision, FirstRevision: row.FirstRevision, State: stateStopped, Points: []core.GeoPoint{}, MetersPerSecond: usualSpeed, Repeat: repeatOnce,
		Since: now, EndsAt: now, MayLastUntil: now, Now: now, PhoneRevision: row.PhoneRevision, StartedBy: starterOf(row),
	}
	if row.Revision == 0 {
		return &core.Output[MockLocation]{Body: shown}, nil
	}
	shown.MetersPerSecond, shown.Repeat, shown.Since, shown.EndsAt = row.MetersPerSecond, row.Repeat, row.Since, row.EndsAt
	shown.MayLastUntil = row.MayLastUntil
	if !isGoing(row) || !now.Before(row.EndsAt) {
		shown.Since = row.EndsAt
		return &core.Output[MockLocation]{Body: shown}, nil
	}
	if shown.Points, err = pointsOf(row); err != nil {
		return nil, err
	}
	shown.State, shown.Problem, shown.IsPaused, shown.Travelled = row.State, row.Problem, row.IsPaused, row.Travelled
	return &core.Output[MockLocation]{Body: shown}, nil
}

func starterOf(row store.MockLocation) *Starter {
	if row.Revision == 0 {
		return nil
	}
	starter := &Starter{Kind: "device", Name: row.StarterName}
	if row.SessionID != nil {
		starter.Kind, starter.SessionID = "agent", row.SessionID.String()
	}
	return starter
}

func (s *Service) StartForAgent(ctx context.Context, deviceID string, wanted core.MockLocationWish) (core.StartedMockLocation, error) {
	user, err := s.users.PhoneUser(ctx, wanted.SessionID)
	if err != nil {
		return core.StartedMockLocation{}, err
	}
	if err := s.canStart(ctx, deviceID); err != nil {
		return core.StartedMockLocation{}, err
	}
	row, err := s.begin(ctx, deviceID, wish{
		points: wanted.Points, metersPerSecond: wanted.MetersPerSecond, repeat: wanted.Repeat, lasts: wanted.Lasts,
		starter: user.Title, sessionID: &wanted.SessionID, whileHeld: wanted.WhileHeld, replaces: wanted.Replaces,
	})
	if err != nil {
		return core.StartedMockLocation{}, err
	}
	answered, err := s.awaitPhone(ctx, deviceID, row.FirstRevision)
	return core.StartedMockLocation{EndsAt: row.EndsAt, Problem: answered.Problem}, err
}

func (s *Service) awaitPhone(ctx context.Context, deviceID string, firstRevision int64) (store.MockLocation, error) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		row, err := s.settleOne(ctx, deviceID, 0, false)
		switch {
		case err != nil:
			return row, err
		case row.FirstRevision != firstRevision || row.State == stateStopped:
			row.Problem = problemReplaced
			return row, nil
		case row.State != stateAsked:
			return row, nil
		}
		select {
		case <-ctx.Done():
			return row, ctx.Err()
		case <-ticker.C:
		}
	}
}

func (s *Service) ChangeForAgent(ctx context.Context, sessionID uuid.UUID, deviceID string, change core.MockLocationChange) error {
	_, err := s.alterRunning(ctx, deviceID, change, startedIn(sessionID))
	return err
}

func (s *Service) StopForAgent(ctx context.Context, sessionID uuid.UUID, deviceID string) error {
	row, hasEnded, err := s.end(ctx, deviceID, startedIn(sessionID))
	switch {
	case err != nil || hasEnded:
		return err
	case isGoing(row):
		return errNotYours
	default:
		return errNoneNow
	}
}
