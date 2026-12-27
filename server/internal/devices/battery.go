package devices

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const clockTolerance = 5 * time.Minute

var (
	errBatterySyncOff = errors.New("battery sync is off for this device")
	errInvalidBattery = errors.New("the battery needs a level from 0 to 100 and the time it was measured")
	errFutureBattery  = errors.New("the battery was measured in the future, check the clock of this device")
)

func (s *Service) ReportBattery(ctx context.Context, deviceID string, report nodelink.BatteryReport) error {
	if report.Level < 0 || report.Level > 100 || !report.MeasuredAt.After(time.Time{}) {
		return errInvalidBattery
	}
	if report.MeasuredAt.After(s.dependencies.Now().Add(clockTolerance)) {
		return errFutureBattery
	}
	device, err := s.Find(ctx, deviceID)
	if err != nil {
		return err
	}
	if !device.BatterySync {
		return errBatterySyncOff
	}
	told := store.StoreBatteryParams{
		DeviceID:   deviceID,
		Level:      int32(report.Level),
		Charging:   report.Charging,
		Holding:    report.Charging && report.Holding,
		MeasuredAt: report.MeasuredAt,
	}
	stored, err := s.queries.StoreBattery(ctx, told)
	if err != nil {
		return fmt.Errorf("store a battery: %w", err)
	}
	if stored == 0 {
		return nil
	}
	s.publishUpdate(deviceID)
	return s.keepBattery(ctx, told)
}

func (s *Service) batteryHandler(nodeID string) nodelink.Handler {
	return func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
		var report nodelink.BatteryReport
		if err := json.Unmarshal(body, &report); err != nil {
			return nil, nodelink.Errorf(nodelink.CodeInvalid, "the battery report is not valid")
		}
		err := s.ReportBattery(ctx, nodeID, report)
		switch {
		case errors.Is(err, core.ErrNotFound):
			return nil, nodelink.Errorf(nodelink.CodeNotFound, "this device is not known yet")
		case errors.Is(err, errBatterySyncOff):
			return nil, nodelink.Errorf(nodelink.CodeForbidden, "%v", err)
		case errors.Is(err, errInvalidBattery), errors.Is(err, errFutureBattery):
			return nil, nodelink.Errorf(nodelink.CodeInvalid, "%v", err)
		case err != nil:
			return nil, err
		}
		return struct{}{}, nil
	}
}
