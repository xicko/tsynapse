package devices

import (
	"context"
	"fmt"

	"github.com/xicko/tsynapse/server/internal/devices/store"
	"github.com/xicko/tsynapse/server/internal/identity"
)

type view struct {
	caller identity.Caller
	cards  map[string][]store.DeviceCard
	places map[string]store.DevicePlace
	known  []store.Device
	ready  map[string]WakeReadiness
	wakes  bool
}

func (s *Service) view(ctx context.Context) (view, error) {
	known, err := s.queries.ListKnownDevices(ctx)
	if err != nil {
		return view{}, fmt.Errorf("list the known devices: %w", err)
	}
	cards, err := s.queries.ListCards(ctx, "")
	if err != nil {
		return view{}, fmt.Errorf("read the network cards: %w", err)
	}
	places, err := s.placesByDevice(ctx)
	if err != nil {
		return view{}, err
	}
	ready, err := s.readinessByDevice(ctx)
	if err != nil {
		return view{}, err
	}
	wakes, err := s.wakes(ctx)
	if err != nil {
		return view{}, err
	}
	caller, _ := identity.FromContext(ctx)
	return view{caller: caller, cards: byDevice(cards), places: places, known: known, ready: ready, wakes: wakes}, nil
}

func (s *Service) mayLocate(caller identity.Caller, device store.Device) bool {
	return s.dependencies.IsOwner(caller, device.OwnerLogin)
}

func (s *Service) toDevice(row store.GetDeviceRow, seen view) Device {
	cards := seen.cards[row.Device.ID]
	asleep := sleeper{deviceID: row.Device.ID, cards: cards, places: seen.places}
	help := s.wakeHelpFor(asleep, row.MacAddress, seen.wakes)
	device := Device{
		ID:          row.Device.ID,
		Name:        row.Device.Name,
		DisplayName: toCoreDevice(row).DisplayName(),
		Hostname:    row.Device.Hostname,
		OS:          row.Device.Os,
		OwnerLogin:  row.Device.OwnerLogin,

		BelongsToOther: s.dependencies.BelongsToOther(row.Device.OwnerLogin),

		Addresses:        make([]string, 0, len(row.Device.Addresses)),
		Tags:             row.Device.Tags,
		Online:           row.Device.Online && !s.power.isGone(row.Device.ID),
		LostLine:         s.lostLines.has(row.Device.ID),
		Current:          row.Device.ID == seen.caller.DeviceID,
		LastSeenAt:       row.Device.LastSeenAt,
		KeyExpiresAt:     row.Device.KeyExpiresAt,
		KeyExpired:       row.Device.KeyExpired,
		Battery:          toBattery(row),
		Config:           toConfig(row),
		Facts:            toFacts(row),
		FoundADBPort:     toFoundADBPort(row),
		DebuggingIsOff:   row.Device.WirelessDebuggingIsOff,
		DebuggingMayBeOn: row.Device.WirelessDebuggingMayBeOn,
		LastWake:         toWake(row, s.dependencies.Now()),
		HostsHub:         s.hostsHub(row.Device.ID),

		CannotWakeOthers: s.cannotWake.has(row.Device.ID),

		Power:        s.toPower(row.Device.ID, help.Chance),
		PowerChange:  s.toPowerChange(row.Device.ID),
		NetworkCards: toCards(cards),
		ExitNode:     row.Device.IsExitNode,
		JoinedAt:     row.Device.JoinedAt,
		AccessTaken:  toTakenAccess(row.Device),
		AppLock:      toAppLock(row.Device),
	}
	for _, address := range row.Device.Addresses {
		device.Addresses = append(device.Addresses, address.String())
	}
	for _, network := range row.Device.OfferedNetworks {
		device.OfferedNetworks = append(device.OfferedNetworks, network.String())
	}
	if s.mayLocate(seen.caller, row.Device) {
		device.Place = toPlace(row)
		if _, answers := s.phones.lostBy(row.Device.ID); answers && device.Place != nil {
			device.Place.SeenAt = *row.PlaceSeenAt
		}
		device.Connection = s.connectionTo(row.Device.ID)
		device.PhoneState = toPhoneState(row)
		if device.Online {
			device.InUseSince = s.uses.since(row.Device.ID, s.dependencies.Now())
		}
		device.ControlledBy = s.onlookersOf(row.Device.ID)
		help.LastBeside = s.lastBeside(asleep, help.Chance, seen)
	} else {
		help.Helpers = []string{}
	}
	if row.Device.Os != "" && !isPhone(row.Device.Os) && !device.HostsHub {
		device.WakeHelp = &help
		if readiness, isRead := seen.ready[row.Device.ID]; isRead {
			device.WakeReadiness = &readiness
		}
	}
	return device
}

func toBattery(row store.GetDeviceRow) *Battery {
	if row.BatteryLevel == nil || row.BatteryCharging == nil || row.BatteryMeasuredAt == nil {
		return nil
	}
	return &Battery{
		Level:      int(*row.BatteryLevel),
		Charging:   *row.BatteryCharging,
		Holding:    row.BatteryHolding != nil && *row.BatteryHolding,
		MeasuredAt: *row.BatteryMeasuredAt,
	}
}
