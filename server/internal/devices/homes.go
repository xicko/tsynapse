package devices

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices/store"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
)

type HomeChoice string

const (
	homeAutomatic HomeChoice = "automatic"
	homeYes       HomeChoice = "yes"
	homeNo        HomeChoice = "no"
)

type UpdatePlaceInput struct {
	PlaceID uuid.UUID `path:"placeId" format:"uuid"`
	Body    struct {
		Name *string     `json:"name,omitempty" doc:"An empty string removes it" maxLength:"64"`
		Home *HomeChoice `json:"home,omitempty" enum:"automatic,yes,no" doc:"Whether it is home. With automatic the hub finds that out by itself"`
	}
}

func recognisedBy(found spot, remembered []store.PlaceAddress) []uuid.UUID {
	var recognised []uuid.UUID
	for _, known := range remembered {
		isThere := slices.ContainsFunc(found.homes, func(own home) bool { return own.address == known.Address })
		if known.DeviceID == found.deviceID && isThere {
			recognised = append(recognised, known.PlaceID)
		}
	}
	return recognised
}

type crowd struct {
	placeID   uuid.UUID
	computers int
	hasPhone  bool
	hasHub    bool
}

func crowdsOf(there []store.ListAtPlacesRow, hubDevice string) []crowd {
	var crowds []crowd
	for _, device := range there {
		if len(crowds) == 0 || crowds[len(crowds)-1].placeID != device.PlaceID {
			crowds = append(crowds, crowd{placeID: device.PlaceID})
		}
		current := &crowds[len(crowds)-1]
		if isPhone(device.Os) {
			current.hasPhone = true
		} else {
			current.computers++
		}
		current.hasHub = current.hasHub || device.DeviceID == hubDevice
	}
	return crowds
}

func findHome(kept []store.Place, crowds []crowd) uuid.UUID {
	var found uuid.UUID
	chosen := map[uuid.UUID]bool{}
	hasChosen, isChosenInUse := false, false
	for _, place := range kept {
		chosen[place.ID] = place.HomeChosen
		switch {
		case !place.IsHome:
		case place.HomeChosen:
			hasChosen = true
			isChosenInUse = isChosenInUse || place.EmptySince == nil
		default:
			found = place.ID
		}
	}
	candidates := slices.DeleteFunc(slices.Clone(crowds), func(at crowd) bool {
		return chosen[at.placeID] || !at.hasPhone || at.computers == 0
	})
	besideHub := slices.IndexFunc(candidates, func(at crowd) bool { return at.hasHub })
	switch {
	case isChosenInUse:
		return found
	case besideHub >= 0:
		return candidates[besideHub].placeID
	case found != uuid.Nil || hasChosen || len(candidates) == 0:
		return found
	}
	return slices.MinFunc(candidates, func(first, second crowd) int {
		return cmp.Or(cmp.Compare(second.computers, first.computers), slices.Compare(first.placeID[:], second.placeID[:]))
	}).placeID
}

func (s *Service) keepHome(ctx context.Context, now time.Time) (isNew bool, err error) {
	err = pgx.BeginFunc(ctx, s.dependencies.Database, func(transaction pgx.Tx) error {
		queries := s.queries.WithTx(transaction)
		if err := queries.MarkEmptyPlaces(ctx, now); err != nil {
			return fmt.Errorf("mark the places that all devices left: %w", err)
		}
		if err := queries.ForgetKeptPlaces(ctx, now.Add(-placeMemory)); err != nil {
			return fmt.Errorf("forget places: %w", err)
		}
		if err := queries.ForgetPlaceAddresses(ctx); err != nil {
			return fmt.Errorf("forget which addresses devices had at a place: %w", err)
		}
		isNew, err = s.decideHome(ctx, queries)
		return err
	})
	return isNew && err == nil, err
}

func (s *Service) decideHome(ctx context.Context, queries *store.Queries) (isNew bool, err error) {
	if isNew, err = s.storeFoundHome(ctx, queries); err != nil {
		return false, err
	}
	if err := queries.RememberPlaceAddresses(ctx); err != nil {
		return false, fmt.Errorf("remember which addresses devices have at a place: %w", err)
	}
	return isNew, nil
}

func (s *Service) storeFoundHome(ctx context.Context, queries *store.Queries) (isNew bool, err error) {
	kept, err := queries.ListKeptPlaces(ctx)
	if err != nil {
		return false, fmt.Errorf("read the places: %w", err)
	}
	hubDevice := s.HubDevice()
	there, err := queries.ListAtPlaces(ctx, hubDevice)
	if err != nil {
		return false, fmt.Errorf("read which devices are at a place: %w", err)
	}
	found := findHome(kept, crowdsOf(there, hubDevice))
	isKnown := slices.ContainsFunc(kept, func(place store.Place) bool {
		return place.ID == found && place.IsHome && !place.HomeChosen
	})
	if found == uuid.Nil || isKnown {
		return false, nil
	}
	if err := queries.LeaveFoundHome(ctx); err != nil {
		return false, fmt.Errorf("leave the last home: %w", err)
	}
	stored, err := queries.StoreFoundHome(ctx, found)
	if err != nil {
		return false, fmt.Errorf("store which place is home: %w", err)
	}
	return stored > 0, nil
}

func (s *Service) patchPlace(ctx context.Context, input *UpdatePlaceInput) (*core.Empty, error) {
	if err := s.requireOwnPlace(ctx, input.PlaceID); err != nil {
		return nil, err
	}
	err := pgx.BeginFunc(ctx, s.dependencies.Database, func(transaction pgx.Tx) error {
		queries := s.queries.WithTx(transaction)
		if name := input.Body.Name; name != nil {
			if err := queries.StorePlaceName(ctx, store.StorePlaceNameParams{ID: input.PlaceID, Name: storedName(*name)}); err != nil {
				return fmt.Errorf("name a place: %w", err)
			}
		}
		if choice := input.Body.Home; choice != nil {
			chosen := store.StoreChosenHomeParams{ID: input.PlaceID, IsHome: *choice == homeYes, HomeChosen: *choice != homeAutomatic}
			if err := queries.StoreChosenHome(ctx, chosen); err != nil {
				return fmt.Errorf("store whether a place is home: %w", err)
			}
		}
		_, err := s.decideHome(ctx, queries)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("change a place: %w", err)
	}
	s.dependencies.Events.Publish(events.DevicesSynced, nil)
	return &core.Empty{}, nil
}

func (s *Service) requireOwnPlace(ctx context.Context, placeID uuid.UUID) error {
	caller, _ := identity.FromContext(ctx)
	places, err := s.placesByDevice(ctx)
	if err != nil {
		return err
	}
	known, err := s.queries.ListKnownDevices(ctx)
	if err != nil {
		return fmt.Errorf("list the known devices: %w", err)
	}
	isOwn := slices.ContainsFunc(known, func(device store.Device) bool {
		place, isPlaced := places[device.ID]
		return isPlaced && place.PlaceID == placeID && s.mayLocate(caller, device)
	})
	if !isOwn {
		return huma.Error404NotFound("none of your devices is at this place")
	}
	return nil
}
