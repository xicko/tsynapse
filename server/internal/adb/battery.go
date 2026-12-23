package adb

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	batteryInterval = 15 * time.Minute
	batteryDeadline = 30 * time.Second
	oldBattery      = 30 * time.Minute
	missingBattery  = 2 * time.Hour
	noBatteryFor    = 24 * time.Hour
)

var (
	errNoBattery      = errors.New("the device has no battery")
	errUnknownBattery = errors.New("the device answered without a battery level")
	errNotConnected   = errors.New("no allowed computer reaches the device over adb")
)

type batteries struct {
	service *Service
	mutex   sync.Mutex
	rested  map[string]time.Time
}

func (s *Service) followBatteries(ctx context.Context) error {
	reader := &batteries{service: s, rested: map[string]time.Time{}}
	ticker := time.NewTicker(batteryInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			reader.read(ctx)
		}
	}
}

func (b *batteries) read(ctx context.Context) {
	if len(b.service.linkedNodes()) == 0 {
		return
	}
	devices, err := b.service.dependencies.Devices.List(ctx)
	if err != nil {
		b.service.dependencies.Logger.Error("list devices to read batteries over adb", "error", err)
		return
	}
	var reading errgroup.Group
	for _, device := range devices {
		if b.wants(device, time.Now()) {
			reading.Go(func() error {
				b.readOne(ctx, device)
				return nil
			})
		}
	}
	_ = reading.Wait()
}

func (b *batteries) wants(device core.Device, now time.Time) bool {
	if !strings.EqualFold(device.OS, "android") || !device.Online || !device.BatterySync || now.Sub(device.BatteryAt) < oldBattery {
		return false
	}
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return !now.Before(b.rested[device.ID])
}

func (b *batteries) readOne(ctx context.Context, device core.Device) {
	ctx, cancel := context.WithTimeout(ctx, batteryDeadline)
	defer cancel()
	err := b.service.reportBattery(ctx, device)
	switch {
	case errors.Is(err, errNoBattery):
		b.rest(device.ID, noBatteryFor)
	case err != nil:
		b.service.dependencies.Logger.Debug("read a battery over adb", "device", device.ID, "error", shortened(err))
		b.rest(device.ID, missingBattery)
	}
}

func (b *batteries) rest(deviceID string, pause time.Duration) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	b.rested[deviceID] = time.Now().Add(pause)
}

func (s *Service) reportBattery(ctx context.Context, device core.Device) error {
	serial, reachable := serialOf(device)
	if !reachable {
		return nil
	}
	phone := target{deviceID: device.ID, serial: serial}
	connected, found := s.look(ctx, phone)
	nodeID := connected.nodeID
	if nodeID == "" {
		if time.Since(device.BatteryAt) < missingBattery {
			return nil
		}
		var err error
		if nodeID, err = s.reach(ctx, phone, found.free); err != nil {
			return err
		}
	}
	result, err := s.execute(ctx, nodeID, serial, "", []string{"shell", "dumpsys", "battery"})
	if err != nil {
		return err
	}
	level, charging, err := parseBattery(result.Output)
	if err != nil {
		return err
	}
	report := nodelink.BatteryReport{Level: level, Charging: charging, MeasuredAt: time.Now().UTC()}
	return s.dependencies.Devices.ReportBattery(ctx, device.ID, report)
}

func (s *Service) reach(ctx context.Context, phone target, free []string) (string, error) {
	allowed, _ := s.allowedFirst(ctx, phone.deviceID, free)
	for tried := range s.attempts(ctx, allowed, phone) {
		if tried.err == nil && tried.device.State == stateReady {
			return tried.nodeID, nil
		}
	}
	return "", errNotConnected
}

func parseBattery(output string) (level int, charging bool, err error) {
	facts := map[string]string{}
	for line := range strings.Lines(output) {
		name, value, _ := strings.Cut(strings.TrimSpace(line), ":")
		if value = strings.TrimSpace(value); value != "" {
			facts[strings.ToLower(name)] = value
		}
	}
	if facts["present"] == "false" {
		return 0, false, errNoBattery
	}
	filled, levelErr := strconv.Atoi(facts["level"])
	scale, scaleErr := strconv.Atoi(facts["scale"])
	if levelErr != nil || scaleErr != nil || filled < 0 || scale <= 0 {
		return 0, false, errUnknownBattery
	}
	for _, source := range []string{"ac", "usb", "wireless", "dock"} {
		charging = charging || facts[source+" powered"] == "true"
	}
	return min(filled*100/scale, 100), charging, nil
}
