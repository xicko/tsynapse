package devices

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type Service struct {
	dependencies core.Dependencies
	queries      *store.Queries
	presence     presence
	interval     time.Duration
}

func New(dependencies core.Dependencies) *Service {
	return &Service{
		dependencies: dependencies,
		queries:      store.New(dependencies.Database),
		interval:     syncInterval,
	}
}

func (s *Service) Find(ctx context.Context, deviceID string) (core.Device, error) {
	row, err := s.find(ctx, deviceID)
	if err != nil {
		return core.Device{}, err
	}
	return toCoreDevice(row), nil
}

func (s *Service) List(ctx context.Context) ([]core.Device, error) {
	rows, err := s.queries.ListDevices(ctx)
	if err != nil {
		return nil, fmt.Errorf("list devices: %w", err)
	}
	devices := make([]core.Device, 0, len(rows))
	for _, row := range rows {
		devices = append(devices, toCoreDevice(store.GetDeviceRow(row)))
	}
	return devices, nil
}

func (s *Service) ReportBattery(context.Context, string, nodelink.BatteryReport) error {
	return nil
}

func (s *Service) LinkHandlers(string) map[string]nodelink.Handler {
	return nil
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
	return core.Device{
		ID:            row.Device.ID,
		Name:          row.Device.Name,
		Hostname:      row.Device.Hostname,
		OS:            row.Device.Os,
		Address:       mainAddress(row.Device.Addresses),
		Online:        row.Device.Online,
		BatterySync:   config.BatterySyncEnabled,
		AlertsEnabled: config.AlertsEnabled,
		MACAddress:    config.MACAddress,
		ADBPort:       config.ADBPort,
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

func displayName(name string) string {
	label, _, _ := strings.Cut(name, ".")
	return label
}
