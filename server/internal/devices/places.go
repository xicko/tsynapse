package devices

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"net/netip"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/devices/store"
	"github.com/xicko/tsynapse/server/internal/events"
)

const (
	placeInterval = time.Minute
	placeDispute  = 5 * time.Minute
	placeMemory   = 90 * 24 * time.Hour
)

type Place struct {
	ID      string    `json:"id" format:"uuid" doc:"Devices with the same id are on the same real network"`
	Address string    `json:"address" doc:"Its address on that network"`
	SeenAt  time.Time `json:"seenAt" doc:"When it was last there"`

	Name       string `json:"name,omitempty" doc:"Given by the owner"`
	IsHome     bool   `json:"isHome" required:"false" doc:"True at home. The hub finds that out by itself until the owner says it"`
	HomeChosen bool   `json:"homeChosen,omitempty" doc:"The owner said whether it is home, and that wins over what the hub finds"`
}

type toldEndpoints struct {
	askedAt   time.Time
	online    bool
	endpoints []netip.AddrPort
}

type places struct {
	told     map[string]toldEndpoints
	disputed map[uuid.UUID]time.Time
}

func (s *Service) locate(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, statusTimeout)
	defer cancel()
	rows, err := s.queries.ListDevices(ctx)
	if err != nil {
		return fmt.Errorf("list devices: %w", err)
	}
	rows = s.asLastPlaced(rows)
	cards, err := s.queries.ListCards(ctx, "")
	if err != nil {
		return fmt.Errorf("list the network cards: %w", err)
	}
	remembered, err := s.queries.ListPlaceAddresses(ctx)
	if err != nil {
		return fmt.Errorf("read which addresses devices had at a place: %w", err)
	}
	now := s.dependencies.Now()
	if err := s.askWhere(ctx, rows, now); err != nil {
		return err
	}
	s.internet.keep(rows, s.places.told)
	spots := s.places.spots(rows, cards, remembered, now)
	settled, err := s.places.settle(spots, now)
	if err != nil {
		return fmt.Errorf("name a place: %w", err)
	}
	moved, err := s.keepPlaces(ctx, rows, spots, settled, now)
	if err != nil {
		return err
	}
	isNewHome, err := s.keepHome(ctx, now)
	switch {
	case isNewHome || len(moved) > 1:
		s.dependencies.Events.Publish(events.DevicesSynced, nil)
	case len(moved) == 1:
		s.publishUpdate(moved[0])
	}
	if err != nil {
		return err
	}
	return s.keepPresence(ctx, now)
}

func (s *Service) askWhere(ctx context.Context, rows []store.ListDevicesRow, now time.Time) error {
	current := make(map[string]toldEndpoints, len(rows))
	for _, row := range rows {
		device := row.Device
		if s.dependencies.BelongsToOther(device.OwnerLogin) {
			continue
		}
		known, isKnown := s.places.told[device.ID]
		isFresh := isKnown && known.online == device.Online && (!device.Online || now.Sub(known.askedAt).Abs() < placeInterval)
		address := mainAddress(device.Addresses)
		if !isFresh && address.IsValid() {
			endpoints, err := s.endpointsOf(ctx, address)
			if err != nil {
				return err
			}
			known = toldEndpoints{askedAt: now, online: device.Online, endpoints: endpoints}
		}
		current[device.ID] = known
	}
	s.places.told = current
	return nil
}

func (p *places) spots(rows []store.ListDevicesRow, cards []store.DeviceCard, remembered []store.PlaceAddress, now time.Time) []spot {
	cardsOf := byDevice(cards)
	var spots []spot
	for _, row := range rows {
		device := row.Device
		endpoints := p.told[device.ID].endpoints
		isForgotten := !device.Online && device.LastSeenAt != nil && now.Sub(*device.LastSeenAt) > placeMemory
		if len(endpoints) == 0 || isForgotten {
			continue
		}
		found := spot{
			whereabouts: readEndpoints(endpoints, cardsOf[device.ID], isPhone(device.Os)),
			deviceID:    device.ID,
			online:      device.Online,
		}
		if row.PlaceID != nil && row.PlaceAddress != nil {
			found.stored, found.placeID, found.address = true, *row.PlaceID, *row.PlaceAddress
		}
		if isLastPlaceKnown(row) && !found.claims() {
			continue
		}
		if device.Online && !found.claims() {
			found.recognised = recognisedBy(found, remembered)
		}
		spots = append(spots, found)
	}
	withoutRepeatedAddresses(spots)
	return spots
}

func isLastPlaceKnown(row store.ListDevicesRow) bool {
	return !row.Device.Online && row.Device.LastSeenAt != nil && row.PlaceSeenAt != nil && !row.PlaceSeenAt.Before(*row.Device.LastSeenAt)
}

func byDevice(cards []store.DeviceCard) map[string][]store.DeviceCard {
	grouped := map[string][]store.DeviceCard{}
	for _, card := range cards {
		grouped[card.DeviceID] = append(grouped[card.DeviceID], card)
	}
	return grouped
}

func isPhone(system string) bool {
	return slices.ContainsFunc([]string{"android", "ios", "tvos"}, func(phone string) bool { return strings.EqualFold(phone, system) })
}

type settledPlace struct {
	id      uuid.UUID
	address netip.Addr
}

func (p *places) settle(spots []spot, now time.Time) (map[string]settledPlace, error) {
	settled := map[string]settledPlace{}
	taken := map[uuid.UUID]bool{}
	disputes := disputes{before: p.disputed, still: map[uuid.UUID]time.Time{}, now: now}
	for _, group := range besideEachOther(spots) {
		if !isSure(spots, group) {
			continue
		}
		isOnline := slices.ContainsFunc(group, func(member int) bool { return spots[member].online })
		claims := claimsOf(spots, group)
		mayTake := func(claimed uuid.UUID) bool { return !isOnline || !taken[claimed] || disputes.mayShare(claimed) }
		var chosen uuid.UUID
		if index := slices.IndexFunc(claims, mayTake); index >= 0 {
			chosen = claims[index]
		} else {
			created, err := uuid.NewV7()
			if err != nil {
				return nil, err
			}
			chosen = created
		}
		taken[chosen] = taken[chosen] || isOnline
		for _, member := range group {
			if address, found := addressAmong(spots, group, member); found {
				settled[spots[member].deviceID] = settledPlace{id: chosen, address: address}
			}
		}
	}
	p.disputed = disputes.still
	return settled, nil
}

func isSure(spots []spot, group []int) bool {
	return slices.ContainsFunc(group, func(member int) bool {
		return slices.ContainsFunc(spots[member].homes, func(own home) bool { return own.sure })
	})
}

type disputes struct {
	before map[uuid.UUID]time.Time
	still  map[uuid.UUID]time.Time
	now    time.Time
}

func (d disputes) mayShare(placeID uuid.UUID) bool {
	since, isKnown := d.before[placeID]
	if !isKnown {
		since = d.now
	}
	if d.now.Sub(since).Abs() >= placeDispute {
		return false
	}
	d.still[placeID] = since
	return true
}

func claimsOf(spots []spot, group []int) []uuid.UUID {
	votes := map[uuid.UUID]int{}
	for _, member := range group {
		if spots[member].claims() {
			votes[spots[member].placeID]++
		}
		for _, placeID := range spots[member].recognised {
			votes[placeID]++
		}
	}
	return slices.SortedFunc(maps.Keys(votes), func(first, second uuid.UUID) int {
		return cmp.Or(cmp.Compare(votes[second], votes[first]), slices.Compare(first[:], second[:]))
	})
}

func addressAmong(spots []spot, group []int, member int) (netip.Addr, bool) {
	homes := spots[member].homes
	if len(homes) == 0 {
		return netip.Addr{}, false
	}
	shared := slices.IndexFunc(homes, func(own home) bool {
		return slices.ContainsFunc(group, func(other int) bool {
			return other != member && slices.ContainsFunc(spots[other].homes, own.shares)
		})
	})
	return homes[max(shared, 0)].address, true
}

func (s *Service) keepPlaces(ctx context.Context, rows []store.ListDevicesRow, spots []spot, settled map[string]settledPlace, now time.Time) (changed []string, err error) {
	left, err := s.forgetPlaces(ctx, rows, spots, settled, now)
	if err != nil {
		return nil, err
	}
	moved, err := s.storePlaces(ctx, rows, settled, now)
	if err != nil {
		return nil, err
	}
	return append(moved, left...), nil
}

func (s *Service) forgetPlaces(ctx context.Context, rows []store.ListDevicesRow, spots []spot, settled map[string]settledPlace, now time.Time) (left []string, err error) {
	for _, found := range spots {
		if _, isSettled := settled[found.deviceID]; !isSettled && found.stored && found.online {
			left = append(left, found.deviceID)
		}
	}
	others := []string{}
	for _, row := range rows {
		if !s.dependencies.BelongsToOther(row.Device.OwnerLogin) {
			continue
		}
		others = append(others, row.Device.ID)
		if row.PlaceID != nil {
			left = append(left, row.Device.ID)
		}
	}
	if err := s.queries.ForgetPlaceAddresses(ctx, others); err != nil {
		return nil, fmt.Errorf("forget which addresses devices had at a place: %w", err)
	}
	if err := s.queries.ForgetPlaces(ctx, store.ForgetPlacesParams{Ids: left, ForgottenAt: now.Add(-placeMemory)}); err != nil {
		return nil, fmt.Errorf("forget where devices were: %w", err)
	}
	return left, nil
}

func (s *Service) storePlaces(ctx context.Context, rows []store.ListDevicesRow, settled map[string]settledPlace, now time.Time) (moved []string, err error) {
	for _, row := range rows {
		place, isSettled := settled[row.Device.ID]
		if !isSettled {
			continue
		}
		seenAt := lastThere(row, now)
		isSame := row.PlaceID != nil && *row.PlaceID == place.id && row.PlaceAddress != nil && *row.PlaceAddress == place.address
		if isSame && (row.Device.Online || row.PlaceSeenAt.Equal(seenAt)) {
			continue
		}
		stored := store.StorePlaceParams{DeviceID: row.Device.ID, PlaceID: place.id, Address: place.address, SeenAt: seenAt}
		if err := s.queries.StorePlace(ctx, stored); err != nil {
			return nil, fmt.Errorf("store where a device is: %w", err)
		}
		moved = append(moved, row.Device.ID)
	}
	return moved, nil
}

func lastThere(row store.ListDevicesRow, now time.Time) time.Time {
	switch {
	case row.Device.Online:
		return now
	case row.Device.LastSeenAt != nil:
		return *row.Device.LastSeenAt
	case row.PlaceSeenAt != nil:
		return *row.PlaceSeenAt
	default:
		return now
	}
}

func (s *Service) placesByDevice(ctx context.Context) (map[string]store.DevicePlace, error) {
	rows, err := s.queries.ListPlaces(ctx)
	if err != nil {
		return nil, fmt.Errorf("read where the devices are: %w", err)
	}
	found := make(map[string]store.DevicePlace, len(rows))
	for _, row := range rows {
		found[row.DeviceID] = row
	}
	return found, nil
}

func (s *Service) HubDevice() string {
	hub := s.hubDevice.Load()
	if hub == nil {
		return ""
	}
	return *hub
}

func (s *Service) Beside(ctx context.Context, deviceID string) ([]string, error) {
	beside, err := s.queries.ListBeside(ctx, deviceID)
	if err != nil {
		return nil, fmt.Errorf("read which devices are on the same network: %w", err)
	}
	return beside, nil
}

func placeAddress(row store.GetDeviceRow) netip.Addr {
	if row.PlaceAddress == nil {
		return netip.Addr{}
	}
	return *row.PlaceAddress
}

func toPlace(row store.GetDeviceRow) *Place {
	if row.PlaceID == nil || row.PlaceAddress == nil || row.PlaceSeenAt == nil {
		return nil
	}
	place := &Place{
		ID:         row.PlaceID.String(),
		Address:    row.PlaceAddress.String(),
		SeenAt:     *row.PlaceSeenAt,
		IsHome:     row.PlaceIsHome,
		HomeChosen: row.PlaceHomeChosen,
	}
	if row.PlaceName != nil {
		place.Name = *row.PlaceName
	}
	if row.Device.Online && row.Device.LastSeenAt != nil {
		place.SeenAt = *row.Device.LastSeenAt
	}
	return place
}
