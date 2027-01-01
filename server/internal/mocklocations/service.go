package mocklocations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/mocklocations/store"
	"github.com/xicko/tsynapse/server/internal/poke"
)

const (
	stateStopped = "stopped"
	stateAsked   = "asked"
	stateRunning = "running"
	stateFailed  = "failed"

	problemNotAllowed = "not-allowed"
	problemTakenAway  = "taken-away"
	problemNoAnswer   = "no-answer"
	problemOther      = "other"
	problemReplaced   = "replaced"

	startAction = "device.mock_location.start"
	stopAction  = "device.mock_location.stop"
	allowAction = "device.mock_location.allow"

	answersWithin = time.Minute
	phoneSystem   = "android"
	usualSpeed    = 1.4
)

var (
	errUnknown    = huma.Error404NotFound("the device does not exist")
	errNotAndroid = huma.Error409Conflict("only an Android phone can have a mock location")
	errNoApp      = huma.Error409Conflict("the phone needs the tsynapse app, opened there once")
	errNoneNow    = huma.Error409Conflict("this phone has no mock location now")
	errNotYours   = core.AgentRefusalError("You did not start the mock location of this phone, so you cannot change it.")
	errReplaced   = core.AgentRefusalError("Another mock location began on this phone in the meantime. Ask again if yours should replace it.")
	errMixed      = huma.Error422UnprocessableEntity("change minutes alone, without the speed and the pause")
	errNoChange   = huma.Error422UnprocessableEntity("send what should change")
)

type Service struct {
	dependencies core.Dependencies
	queries      *store.Queries
	apps         core.AppsReached
	allower      core.MockLocationAllower
	users        core.PhoneUsers
	held         core.HeldPhones

	changing sync.Mutex
	changed  chan struct{}
	allowing sync.WaitGroup
	allowed  map[string]allowance
}

type allowance struct {
	startedWith int64
	askedWith   int64
}

func New(dependencies core.Dependencies, apps core.AppsReached, allower core.MockLocationAllower, users core.PhoneUsers, held core.HeldPhones) *Service {
	return &Service{
		dependencies: dependencies,
		queries:      store.New(dependencies.Database),
		apps:         apps,
		allower:      allower,
		users:        users,
		held:         held,
		changed:      make(chan struct{}, 1),
		allowed:      map[string]allowance{},
	}
}

func (s *Service) phone(ctx context.Context, deviceID string) error {
	device, err := s.dependencies.Devices.Find(ctx, deviceID)
	switch {
	case errors.Is(err, core.ErrNotFound):
		return errUnknown
	case err != nil:
		return fmt.Errorf("find the phone of a mock location: %w", err)
	case !strings.EqualFold(device.OS, phoneSystem):
		return errNotAndroid
	default:
		return nil
	}
}

func (s *Service) CanStart(ctx context.Context, sessionID uuid.UUID, deviceID string) (core.ReplacedMockLocation, error) {
	if err := s.canStart(ctx, deviceID); err != nil {
		return core.ReplacedMockLocation{}, err
	}
	running, err := s.find(ctx, deviceID)
	return s.replacedBy(running, sessionID), err
}

func (s *Service) replacedBy(running store.MockLocation, sessionID uuid.UUID) core.ReplacedMockLocation {
	if !isGoing(running) || !s.now().Before(running.EndsAt) || startedIn(sessionID)(running) {
		return core.ReplacedMockLocation{}
	}
	return core.ReplacedMockLocation{Revision: running.FirstRevision, Starter: running.StarterName}
}

func (s *Service) canStart(ctx context.Context, deviceID string) error {
	if err := s.phone(ctx, deviceID); err != nil {
		return err
	}
	isReached, err := s.apps.ReachesApp(ctx, deviceID)
	if err == nil && !isReached {
		err = errNoApp
	}
	return err
}

type wish struct {
	points          []core.GeoPoint
	metersPerSecond float64
	repeat          string
	lasts           time.Duration
	starter         string
	sessionID       *uuid.UUID
	whileHeld       bool
	replaces        int64
}

func (s *Service) begin(ctx context.Context, deviceID string, wanted wish) (store.MockLocation, error) {
	points, err := json.Marshal(wanted.points)
	if err != nil {
		return store.MockLocation{}, fmt.Errorf("write down a route: %w", err)
	}
	return s.alter(ctx, deviceID, func(row *store.MockLocation, now time.Time) error {
		if wanted.sessionID != nil && s.replacedBy(*row, *wanted.sessionID).Revision != wanted.replaces {
			return errReplaced
		}
		next := row.Revision + 1
		*row = store.MockLocation{
			DeviceID: deviceID, Revision: next, FirstRevision: next, PhoneRevision: row.PhoneRevision, State: stateAsked,
			Points: points, MetersPerSecond: wanted.metersPerSecond, Repeat: wanted.repeat,
			Since: now, AskedAt: now, EndsAt: now.Add(wanted.lasts), StarterName: wanted.starter, SessionID: wanted.sessionID, WhileHeld: wanted.whileHeld,
		}
		return nil
	})
}

func (s *Service) alterRunning(ctx context.Context, deviceID string, wanted core.MockLocationChange, isWanted func(store.MockLocation) bool) (store.MockLocation, error) {
	return s.alter(ctx, deviceID, func(row *store.MockLocation, now time.Time) error {
		if !isUnderway(*row, now) {
			return errNoneNow
		}
		if !isWanted(*row) {
			return errNotYours
		}
		moving, err := movementOf(*row)
		if err != nil {
			return err
		}
		row.Travelled, row.Since = moving.at(now).Travelled, now
		if wanted.MetersPerSecond != nil {
			row.MetersPerSecond = *wanted.MetersPerSecond
		}
		if wanted.IsPaused != nil {
			row.IsPaused = *wanted.IsPaused
		}
		if wanted.Lasts != nil {
			row.EndsAt = now.Add(*wanted.Lasts)
		}
		row.Revision++
		return nil
	})
}

func (s *Service) end(ctx context.Context, deviceID string, isWanted func(store.MockLocation) bool) (store.MockLocation, bool, error) {
	hasEnded := false
	row, err := s.alter(ctx, deviceID, func(row *store.MockLocation, now time.Time) error {
		if hasEnded = isGoing(*row) && isWanted(*row); hasEnded {
			stopAt(row, now)
		}
		return nil
	})
	return row, hasEnded, err
}

func anyone(store.MockLocation) bool {
	return true
}

func startedIn(sessionID uuid.UUID) func(store.MockLocation) bool {
	return func(row store.MockLocation) bool { return row.SessionID != nil && *row.SessionID == sessionID }
}

func isUnderway(row store.MockLocation, now time.Time) bool {
	return (row.State == stateAsked || row.State == stateRunning) && now.Before(row.EndsAt)
}

func isGoing(row store.MockLocation) bool {
	return row.State != "" && row.State != stateStopped
}

func stopAt(row *store.MockLocation, now time.Time) {
	row.Revision++
	row.State, row.Problem, row.Points = stateStopped, "", []byte("[]")
	row.IsPaused, row.Travelled, row.Since, row.EndsAt = false, 0, now, now
}

func (s *Service) alter(ctx context.Context, deviceID string, change func(row *store.MockLocation, now time.Time) error) (store.MockLocation, error) {
	s.changing.Lock()
	defer s.changing.Unlock()
	before, err := s.find(ctx, deviceID)
	if err != nil {
		return store.MockLocation{}, err
	}
	row := before
	now := s.now()
	if err := change(&row, now); err != nil {
		return before, err
	}
	row.MayLastUntil = mayLastUntil(before, row, now)
	if isSame(before, row) {
		return row, nil
	}
	if err := s.queries.SaveMockLocation(ctx, store.SaveMockLocationParams(row)); err != nil {
		return store.MockLocation{}, fmt.Errorf("store a mock location: %w", err)
	}
	s.dependencies.Events.Publish(events.MockLocationUpdated, events.DeviceData{DeviceID: deviceID})
	if row.Revision > max(before.Revision, row.PhoneRevision) {
		s.dependencies.Push.Nudge(deviceID, core.NudgeMockLocation)
	}
	poke.Send(s.changed)
	return row, nil
}

func mayLastUntil(before, row store.MockLocation, now time.Time) time.Time {
	hasConfirmed := row.PhoneRevision == row.Revision
	switch {
	case hasConfirmed && row.State == stateFailed:
		return now
	case !hasConfirmed && before.MayLastUntil.After(row.EndsAt):
		return before.MayLastUntil
	}
	return row.EndsAt
}

func isSame(one, other store.MockLocation) bool {
	return one.Revision == other.Revision && one.PhoneRevision == other.PhoneRevision && one.State == other.State && one.Problem == other.Problem && one.AskedAt.Equal(other.AskedAt)
}

func (s *Service) find(ctx context.Context, deviceID string) (store.MockLocation, error) {
	row, err := s.queries.FindMockLocation(ctx, deviceID)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.MockLocation{DeviceID: deviceID}, nil
	}
	if err != nil {
		return store.MockLocation{}, fmt.Errorf("find a mock location: %w", err)
	}
	return row, nil
}

func (s *Service) now() time.Time {
	return s.dependencies.Now().UTC().Truncate(time.Microsecond)
}

func movementOf(row store.MockLocation) (movement, error) {
	points, err := pointsOf(row)
	if err != nil {
		return movement{}, err
	}
	return movement{
		points: points, metersPerSecond: row.MetersPerSecond, repeat: row.Repeat, isPaused: row.IsPaused,
		travelled: row.Travelled, since: row.Since,
	}, nil
}

func pointsOf(row store.MockLocation) ([]core.GeoPoint, error) {
	var points []core.GeoPoint
	if err := json.Unmarshal(row.Points, &points); err != nil {
		return nil, fmt.Errorf("read the route of a mock location: %w", err)
	}
	return points, nil
}

func (s *Service) record(ctx context.Context, action, deviceID string, err error) {
	outcome := core.Succeeded
	var refusal huma.StatusError
	switch {
	case errors.As(err, &refusal):
		outcome = core.Refused
	case err != nil:
		outcome = core.Failed
	}
	if recorded := s.dependencies.Audit.Record(context.WithoutCancel(ctx), action, deviceID, outcome); recorded != nil {
		s.dependencies.Logger.Error("record a mock location", "device", deviceID, "error", recorded)
	}
}
