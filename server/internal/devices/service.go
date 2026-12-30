package devices

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/wording"
)

type Service struct {
	dependencies core.Dependencies
	queries      *store.Queries
	presence     presence
	interval     time.Duration
	wakeInterval time.Duration
	wakeStarted  chan struct{}
	networks     nodeNetworks
	places       places
	internet     internet
	signs        signs
	uses         uses
	connections  atomic.Pointer[map[string]Connection]

	power         powerChanges
	powerInterval time.Duration
	powerStarted  chan struct{}

	answers        func(ctx context.Context, address netip.AddrPort) bool
	portsCheckedAt time.Time
	knownHubID     atomic.Pointer[string]
	hubAddresses   func() []string
	hubDevice      atomic.Pointer[string]
	syncedAt       atomic.Pointer[time.Time]
	reconnectedAt  atomic.Pointer[time.Time]
	startedAt      time.Time
	heard          heard
	doors          *doors
	apps           Apps
	sites          Sites
	testPhones     core.MarkedPhones
	online         core.Lasting
	givers         core.Givers
	lostLines      lostLines
	cannotWake     marked
	phones         askedPhones
	habits         Habits
	onlookers      core.Onlookers
	tell           core.TellMoment
}

func New(dependencies core.Dependencies) *Service {
	service := &Service{
		dependencies:  dependencies,
		queries:       store.New(dependencies.Database),
		interval:      syncInterval,
		wakeInterval:  wakeCheckInterval,
		wakeStarted:   make(chan struct{}, 1),
		powerInterval: powerCheckInterval,
		powerStarted:  make(chan struct{}, 1),
		answers:       answersOnPort,
		hubAddresses:  func() []string { return []string{} },
		startedAt:     dependencies.Now(),
		tell:          func(core.Moment) {},
		doors:         newDoors(),
		internet:      internet{looked: make(chan struct{})},
	}
	service.dependencies.Devices = service
	return service
}

func (s *Service) Find(ctx context.Context, deviceID string) (core.Device, error) {
	row, err := s.find(ctx, deviceID)
	if err != nil {
		return core.Device{}, err
	}
	return s.toCore(row), nil
}

func (s *Service) toCore(row store.GetDeviceRow) core.Device {
	device := toCoreDevice(row)
	device.Online = device.Online && !s.power.isGone(device.ID)
	device.BelongsToOther = s.dependencies.BelongsToOther(row.Device.OwnerLogin)
	return device
}

func (s *Service) List(ctx context.Context) ([]core.Device, error) {
	rows, err := s.queries.ListDevices(ctx)
	if err != nil {
		return nil, fmt.Errorf("list devices: %w", err)
	}
	devices := make([]core.Device, 0, len(rows))
	for _, row := range rows {
		device := s.toCore(store.GetDeviceRow(row))
		device.HeardAt = s.heard.from(device.ID)
		device.UsesHub = row.Device.UsesHub || !device.HeardAt.IsZero()
		devices = append(devices, device)
	}
	return devices, nil
}

func (s *Service) UseHubAddresses(addresses func() []string) {
	s.hubAddresses = addresses
}

func (s *Service) HubID(ctx context.Context) (string, error) {
	if known := s.knownHubID.Load(); known != nil {
		return *known, nil
	}
	id, err := s.queries.GetHubID(ctx)
	if err != nil {
		return "", fmt.Errorf("read the id of the hub: %w", err)
	}
	text := id.String()
	s.knownHubID.Store(&text)
	return text, nil
}

func (s *Service) LinkHandlers(nodeID string) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{
		nodelink.MethodBatteryReport: s.batteryHandler(nodeID),
		nodelink.MethodWakeCards:     s.cardsHandler(nodeID),
		nodelink.MethodWakeReadiness: s.readinessHandler(nodeID),
		nodelink.MethodPowerOffer:    s.offerHandler(nodeID),
		nodelink.MethodPowerFailed:   s.failureHandler(nodeID),
	}
}

func (s *Service) find(ctx context.Context, deviceID string) (store.GetDeviceRow, error) {
	row, err := s.queries.GetDevice(ctx, deviceID)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.GetDeviceRow{}, core.ErrNotFound
	}
	if err != nil {
		return store.GetDeviceRow{}, fmt.Errorf("read a device: %w", err)
	}
	return row, nil
}

func toCoreDevice(row store.GetDeviceRow) core.Device {
	config := toConfig(row)
	var battery Battery
	if known := toBattery(row); known != nil {
		battery = *known
	}
	var seenAt time.Time
	if row.Device.LastSeenAt != nil {
		seenAt = *row.Device.LastSeenAt
	}
	appVersion := ""
	if row.FactAppVersion != nil {
		appVersion = *row.FactAppVersion
	}
	return core.Device{
		AppVersion:    appVersion,
		ReceivesFiles: row.ReceivesFiles,

		ReceivesCopies:  row.ReceivesCopies,
		ReceivesChats:   row.ReceivesChats,
		FetchesStraight: row.FetchesStraight,

		ID:               row.Device.ID,
		Name:             row.Device.Name,
		OwnName:          config.Name,
		Hostname:         row.Device.Hostname,
		OS:               row.Device.Os,
		Address:          mainAddress(row.Device.Addresses),
		PlaceAddress:     placeAddress(row),
		Online:           row.Device.Online,
		BatterySync:      config.BatterySyncEnabled,
		BatteryAt:        battery.MeasuredAt,
		AlertsEnabled:    config.AlertsEnabled,
		ADBPort:          usedADBPort(row),
		ADBGuessed:       row.AdbPort == nil && row.FoundAdbSource != nil && *row.FoundAdbSource == foundByHub,
		ADBPairs:         row.AdbPort == nil && row.FoundAdbPort != nil && row.FoundAdbWireless,
		DebuggingIsOff:   row.Device.WirelessDebuggingIsOff,
		DebuggingMayBeOn: row.Device.WirelessDebuggingMayBeOn,
		AgentUse:         row.AgentUse,
		LastSeenAt:       seenAt,
		Battery:          battery.Level,
		Charging:         battery.Charging,
		OwnerLogin:       row.Device.OwnerLogin,
		Language:         wording.Nearest(row.Language),
		HasNoAccess:      row.Device.AccessTakenAt != nil,
	}
}

func mainAddress(addresses []netip.Addr) netip.Addr {
	for _, address := range addresses {
		if address.Is4() {
			return address
		}
	}
	if len(addresses) > 0 {
		return addresses[0]
	}
	return netip.Addr{}
}
