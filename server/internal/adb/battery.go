package adb

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	batteryInterval = 15 * time.Minute
	batteryDeadline = 30 * time.Second
	oldBattery      = 30 * time.Minute
	missingBattery  = 2 * time.Hour
	noBatteryFor    = 24 * time.Hour

	statusNotCharging = "4"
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
	if !strings.EqualFold(device.OS, "android") || !device.Online || !device.BatterySync || device.BelongsToOther || now.Sub(device.BatteryAt) < oldBattery {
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
	phone, reachable := targetOf(device)
	if !reachable {
		return nil
	}
	connected, found := s.look(ctx, phone)
	nodeID := connected.nodeID
	if nodeID == "" {
		if clock.Since(device.BatteryAt) < missingBattery {
			return nil
		}
		var err error
		if nodeID, err = s.reach(ctx, phone, found); err != nil {
			return err
		}
	}
	result, err := s.execute(ctx, nodeID, phone.serial, "", []string{"shell", "dumpsys", "battery"})
	if err != nil {
		return err
	}
	report, err := parseBattery(result.Output)
	if err != nil {
		return err
	}
	report.MeasuredAt = time.Now().UTC()
	return s.dependencies.Devices.ReportBattery(ctx, device.ID, report)
}

func (s *Service) reach(ctx context.Context, phone target, found standing) (string, error) {
	allowed, _ := found.order.allowedFirst(found.free)
	for tried := range s.attempts(ctx, allowed, phone) {
		if tried.err == nil && tried.device.State == stateReady {
			return tried.nodeID, nil
		}
	}
	return "", errNotConnected
}

func parseBattery(output string) (nodelink.BatteryReport, error) {
	facts := map[string]string{}
	for line := range strings.Lines(output) {
		name, value, _ := strings.Cut(strings.TrimSpace(line), ":")
		if value = strings.TrimSpace(value); value != "" {
			facts[strings.ToLower(name)] = value
		}
	}
	if facts["present"] == "false" {
		return nodelink.BatteryReport{}, errNoBattery
	}
	filled, levelErr := strconv.Atoi(facts["level"])
	scale, scaleErr := strconv.Atoi(facts["scale"])
	if levelErr != nil || scaleErr != nil || filled < 0 || scale <= 0 {
		return nodelink.BatteryReport{}, errUnknownBattery
	}
	report := nodelink.BatteryReport{Level: min(filled*100/scale, 100)}
	for _, source := range []string{"ac", "usb", "wireless", "dock"} {
		report.Charging = report.Charging || facts[source+" powered"] == "true"
	}
	report.Holding = report.Charging && report.Level < 100 && facts["status"] == statusNotCharging
	return report, nil
}
