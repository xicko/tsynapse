package devices

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices/store"
)

const (
	foundByDevice = "device"
	foundByHub    = "hub"

	usualADBPort      = 5555
	portCheckInterval = 10 * time.Minute
	portCheckTimeout  = 2 * time.Second
)

type FoundADBPort struct {
	Port              int       `json:"port" minimum:"1" maximum:"65535"`
	Source            string    `json:"source" enum:"device,hub" doc:"Who found it: the device itself, or the hub, which tries port 5555"`
	WirelessDebugging bool      `json:"wirelessDebugging" doc:"True for the port of Android's Wireless debugging, where a computer has to be paired first"`
	FoundAt           time.Time `json:"foundAt"`
}

type reportedPort struct {
	Port              int32
	WirelessDebugging bool
	IsOff             bool
	MayBeOn           bool
}

func (s *Service) reportADBPort(ctx context.Context, deviceID string, reported reportedPort) error {
	changed, turnedOn := false, false
	err := pgx.BeginFunc(ctx, s.dependencies.Database, func(transaction pgx.Tx) error {
		queries := s.queries.WithTx(transaction)
		locked, err := queries.LockDevice(ctx, deviceID)
		if err != nil {
			return fmt.Errorf("lock a device: %w", err)
		}
		if locked == 0 {
			return core.ErrNotFound
		}
		isOff := reported.Port == 0 && reported.IsOff
		noted, err := queries.NoteWirelessDebugging(ctx, store.NoteWirelessDebuggingParams{ID: deviceID, IsOff: isOff, MayBeOn: reported.MayBeOn})
		if err != nil {
			return fmt.Errorf("note whether wireless debugging is off: %w", err)
		}
		changed, turnedOn = noted > 0, noted > 0 && !isOff
		if reported.Port == 0 {
			forgotten, err := queries.ForgetADBPort(ctx, store.ForgetADBPortParams{DeviceID: deviceID, Source: foundByDevice})
			changed = changed || forgotten > 0
			return err
		}
		stored, err := queries.StoreADBPort(ctx, store.StoreADBPortParams{
			DeviceID:          deviceID,
			Port:              reported.Port,
			Source:            foundByDevice,
			WirelessDebugging: reported.WirelessDebugging,
			FoundAt:           s.dependencies.Now(),
		})
		if err != nil {
			return err
		}
		freed, err := queries.ForgetTypedADBPort(ctx, store.ForgetTypedADBPortParams{DeviceID: deviceID, Port: reported.Port})
		changed = changed || stored+freed > 0
		return err
	})
	if err != nil {
		return fmt.Errorf("report an adb port: %w", err)
	}
	if turnedOn {
		s.dependencies.Push.Withdraw(wirelessDebuggingKey + deviceID)
	}
	if changed {
		s.publishUpdate(deviceID)
	}
	return nil
}

func (s *Service) checkUsualPorts(ctx context.Context) error {
	now := s.dependencies.Now()
	if since := now.Sub(s.portsCheckedAt); since >= 0 && since < portCheckInterval {
		return nil
	}
	s.portsCheckedAt = now
	rows, err := s.queries.ListDevices(ctx)
	if err != nil {
		return fmt.Errorf("list the devices to check for adb: %w", err)
	}
	failures := make([]error, len(rows))
	var checking sync.WaitGroup
	for index, listed := range rows {
		row := store.GetDeviceRow(listed)
		switch {
		case s.dependencies.BelongsToOther(row.Device.OwnerLogin):
			failures[index] = s.forgetUsualPort(ctx, row)
		case mayHaveUsualPort(row):
			checking.Go(func() { failures[index] = s.checkUsualPort(ctx, row) })
		}
	}
	checking.Wait()
	return errors.Join(failures...)
}

func mayHaveUsualPort(row store.GetDeviceRow) bool {
	isKnownBetter := row.AdbPort != nil || (row.FoundAdbSource != nil && *row.FoundAdbSource == foundByDevice)
	return row.Device.Online && !isKnownBetter && strings.EqualFold(row.Device.Os, "android")
}

func (s *Service) checkUsualPort(ctx context.Context, row store.GetDeviceRow) error {
	address := mainAddress(row.Device.Addresses)
	if !address.IsValid() {
		return nil
	}
	if !s.answers(ctx, netip.AddrPortFrom(address, usualADBPort)) {
		return s.forgetUsualPort(ctx, row)
	}
	changed, err := s.queries.StoreADBPort(ctx, store.StoreADBPortParams{
		DeviceID: row.Device.ID,
		Port:     usualADBPort,
		Source:   foundByHub,
		FoundAt:  s.dependencies.Now(),
	})
	if err != nil {
		return fmt.Errorf("remember the adb port of a device: %w", err)
	}
	if changed > 0 {
		s.publishUpdate(row.Device.ID)
	}
	return nil
}

func (s *Service) forgetUsualPort(ctx context.Context, row store.GetDeviceRow) error {
	if row.FoundAdbSource == nil || *row.FoundAdbSource != foundByHub {
		return nil
	}
	forgotten, err := s.queries.ForgetADBPort(ctx, store.ForgetADBPortParams{DeviceID: row.Device.ID, Source: foundByHub})
	if err != nil {
		return fmt.Errorf("forget the adb port of a device: %w", err)
	}
	if forgotten > 0 {
		s.publishUpdate(row.Device.ID)
	}
	return nil
}

func answersOnPort(ctx context.Context, address netip.AddrPort) bool {
	dialer := net.Dialer{Timeout: portCheckTimeout}
	connection, err := dialer.DialContext(ctx, "tcp", address.String())
	if err != nil {
		return false
	}
	_ = connection.Close()
	return true
}

func usedADBPort(row store.GetDeviceRow) int {
	switch {
	case row.AdbPort != nil:
		return int(*row.AdbPort)
	case row.FoundAdbPort != nil:
		return int(*row.FoundAdbPort)
	default:
		return 0
	}
}

func toFoundADBPort(row store.GetDeviceRow) *FoundADBPort {
	if row.FoundAdbPort == nil || row.FoundAdbSource == nil || row.FoundAdbAt == nil {
		return nil
	}
	return &FoundADBPort{
		Port:              int(*row.FoundAdbPort),
		Source:            *row.FoundAdbSource,
		WirelessDebugging: row.FoundAdbWireless,
		FoundAt:           *row.FoundAdbAt,
	}
}
