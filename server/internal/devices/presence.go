package devices

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices/store"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
)

type Presence struct {
	State        HomeState  `json:"state" enum:"home,away,unknown" doc:"Where the phone is that the owner carries. Unknown also for a caller who does not own it"`
	Since        *time.Time `json:"since,omitempty"`
	DeviceID     string     `json:"deviceId,omitempty" doc:"The phone that the owner carries. Missing until the hub knows it"`
	DeviceChosen bool       `json:"deviceChosen,omitempty" doc:"The owner said which phone it is. Otherwise the hub takes the one that last came or went"`
}

type UpdatePresenceInput struct {
	Body struct {
		DeviceID string `json:"deviceId" maxLength:"64" doc:"An empty string lets the hub find it out again"`
	}
}

func (s *Service) keepPresence(ctx context.Context, now time.Time) error {
	hasChanged := false
	var moments []core.Moment
	err := pgx.BeginFunc(ctx, s.dependencies.Database, func(transaction pgx.Tx) error {
		queries := s.queries.WithTx(transaction)
		if err := queries.ForgetPresence(ctx); err != nil {
			return fmt.Errorf("forget the presence of removed devices: %w", err)
		}
		all, err := queries.ListWhereabouts(ctx, s.HubDevice())
		if err != nil {
			return fmt.Errorf("read where the phones are: %w", err)
		}
		all = s.asLastSeen(all)
		known, err := queries.ListPresence(ctx)
		if err != nil {
			return fmt.Errorf("read who is at home: %w", err)
		}
		moments, hasChanged, err = s.storePresence(ctx, queries, all, known, now)
		return err
	})
	if err != nil {
		return err
	}
	if hasChanged {
		s.dependencies.Events.Publish(events.PresenceUpdated, nil)
	}
	s.tellAll(moments)
	return nil
}

func (s *Service) storePresence(ctx context.Context, queries *store.Queries, all []store.ListWhereaboutsRow, known []store.DevicePresence, now time.Time) (moments []core.Moment, hasChanged bool, err error) {
	phones := slices.DeleteFunc(slices.Clone(all), func(device store.ListWhereaboutsRow) bool { return !device.IsOwn || !isCarriable(device.Os) })
	carried, isChosen := "", false
	previous := map[string]store.DevicePresence{}
	for _, presence := range known {
		previous[presence.DeviceID] = presence
		if presence.IsCarried {
			carried, isChosen = presence.DeviceID, presence.IsChosen
		}
	}
	current := signs{}
	var changed, moved []string
	for _, phone := range phones {
		seen := s.signs.next(phone, all, len(s.places.told[phone.DeviceID].endpoints) > 0, now)
		current[phone.DeviceID] = seen
		settled := seen.settle(previous[phone.DeviceID], now)
		if settled.State == previous[phone.DeviceID].State {
			continue
		}
		stored := store.StorePresenceParams{DeviceID: phone.DeviceID, State: settled.State, Since: settled.Since}
		if err := queries.StorePresence(ctx, stored); err != nil {
			return nil, false, fmt.Errorf("store whether a phone is at home: %w", err)
		}
		if kind, isMoment := comingOrLeaving(previous[phone.DeviceID], settled); isMoment {
			moments = append(moments, core.Moment{Kind: kind, DeviceID: phone.DeviceID})
		}
		changed = append(changed, phone.DeviceID)
		if hasMoved(previous[phone.DeviceID], settled) {
			moved = append(moved, phone.DeviceID)
		}
	}
	s.signs = current
	found := carried
	if !isChosen {
		found = findCarried(phones, moved, carried)
	}
	if found != carried {
		if err := carry(ctx, queries, found, false, now); err != nil {
			return nil, false, err
		}
	}
	return moments, found != carried || slices.Contains(changed, found), nil
}

func carry(ctx context.Context, queries *store.Queries, deviceID string, isChosen bool, now time.Time) error {
	if err := queries.LeaveCarriedDevice(ctx); err != nil {
		return fmt.Errorf("leave the phone that was carried: %w", err)
	}
	if err := queries.StoreCarriedDevice(ctx, store.StoreCarriedDeviceParams{DeviceID: deviceID, Now: now, IsChosen: isChosen}); err != nil {
		return fmt.Errorf("store which phone is carried: %w", err)
	}
	return nil
}

func (s *Service) carriedBy(ctx context.Context, caller identity.Caller) (store.DevicePresence, bool, error) {
	row, err := s.queries.GetCarriedDevice(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.DevicePresence{}, false, nil
	}
	if err != nil {
		return store.DevicePresence{}, false, fmt.Errorf("read which phone is carried: %w", err)
	}
	return row.DevicePresence, s.mayLocate(caller, row.Device), nil
}

func (s *Service) CarriedPhone(ctx context.Context) (string, error) {
	row, err := s.queries.GetCarriedDevice(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read which phone is carried: %w", err)
	}
	return row.DevicePresence.DeviceID, nil
}

func (s *Service) getPresence(ctx context.Context, _ *core.Empty) (*core.Output[Presence], error) {
	caller, _ := identity.FromContext(ctx)
	carried, isOwn, err := s.carriedBy(ctx, caller)
	if err != nil {
		return nil, err
	}
	if !isOwn {
		return &core.Output[Presence]{Body: Presence{State: stateUnknown}}, nil
	}
	body := Presence{
		State:        HomeState(carried.State),
		Since:        &carried.Since,
		DeviceID:     carried.DeviceID,
		DeviceChosen: carried.IsChosen,
	}
	heardAt := s.lastSync()
	if heardAt.IsZero() {
		heardAt = s.startedAt
	}
	if s.dependencies.Now().Sub(heardAt) > unknownAfter {
		body.State, body.Since = stateUnknown, storedTime(heardAt)
	}
	return &core.Output[Presence]{Body: body}, nil
}

func (s *Service) patchPresence(ctx context.Context, input *UpdatePresenceInput) (*core.Empty, error) {
	caller, _ := identity.FromContext(ctx)
	carried, isOwn, err := s.carriedBy(ctx, caller)
	if err != nil {
		return nil, err
	}
	deviceID, isChosen := input.Body.DeviceID, input.Body.DeviceID != ""
	switch {
	case isChosen:
		if err := s.requireOwnPhone(ctx, caller, deviceID); err != nil {
			return nil, err
		}
	case isOwn:
		deviceID = carried.DeviceID
	default:
		return &core.Empty{}, nil
	}
	err = pgx.BeginFunc(ctx, s.dependencies.Database, func(transaction pgx.Tx) error {
		return carry(ctx, s.queries.WithTx(transaction), deviceID, isChosen, s.dependencies.Now())
	})
	if err != nil {
		return nil, fmt.Errorf("change which phone is carried: %w", err)
	}
	s.dependencies.Events.Publish(events.PresenceUpdated, nil)
	return &core.Empty{}, nil
}

func (s *Service) requireOwnPhone(ctx context.Context, caller identity.Caller, deviceID string) error {
	row, err := s.find(ctx, deviceID)
	if err != nil {
		return toProblem(err)
	}
	all, err := s.queries.ListWhereabouts(ctx, s.HubDevice())
	if err != nil {
		return fmt.Errorf("read which phones there are: %w", err)
	}
	index := slices.IndexFunc(all, func(device store.ListWhereaboutsRow) bool { return device.DeviceID == deviceID })
	if index < 0 || !all[index].IsOwn || !s.mayLocate(caller, row.Device) {
		return toProblem(core.ErrNotFound)
	}
	if !isCarriable(all[index].Os) {
		return huma.Error422UnprocessableEntity("only a phone or a tablet can be carried")
	}
	return nil
}
