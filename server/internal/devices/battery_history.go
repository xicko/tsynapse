package devices

import (
	"context"
	"fmt"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices/store"
)

const (
	keepsBatteryFor    = 7 * 24 * time.Hour
	repeatBatteryAfter = time.Hour
)

type BatteryHistory struct {
	From  time.Time       `json:"from"`
	Until time.Time       `json:"until"`
	Items []BatteryMoment `json:"items" nullable:"false" doc:"The oldest first. There is one when something changed, and one after an hour at the latest while the device reports. A longer way between two items is a time without a report"`
}

type BatteryMoment struct {
	At       time.Time `json:"at"`
	Level    int       `json:"level"`
	Charging bool      `json:"charging"`
	Holding  bool      `json:"holding,omitempty"`
}

func (s *Service) keepBattery(ctx context.Context, told store.StoreBatteryParams) error {
	if err := s.queries.ForgetOldBatteryLevels(ctx, s.dependencies.Now().Add(-keepsBatteryFor)); err != nil {
		return fmt.Errorf("forget the battery of long ago: %w", err)
	}
	minute := told.MeasuredAt.Truncate(time.Minute)
	err := s.queries.KeepBatteryLevel(ctx, store.KeepBatteryLevelParams{
		DeviceID: told.DeviceID, Minute: minute, RepeatAfter: minute.Add(-repeatBatteryAfter),
		Level: told.Level, Charging: told.Charging, Holding: told.Holding,
	})
	if err != nil {
		return fmt.Errorf("keep the level of a battery: %w", err)
	}
	return nil
}

func (s *Service) batteryHistory(ctx context.Context, input *PathInput) (*core.Output[BatteryHistory], error) {
	if err := s.dependencies.RequireOwner(ctx, input.DeviceID, "only its owner can see how the battery of this device went"); err != nil {
		return nil, err
	}
	until := s.dependencies.Now().UTC()
	from := until.Add(-keepsBatteryFor)
	rows, err := s.queries.ListBatteryLevels(ctx, store.ListBatteryLevelsParams{DeviceID: input.DeviceID, After: from, Until: until.Add(clockTolerance)})
	if err != nil {
		return nil, fmt.Errorf("list the levels of a battery: %w", err)
	}
	history := BatteryHistory{From: from, Until: until, Items: make([]BatteryMoment, 0, len(rows))}
	for _, row := range rows {
		history.Items = append(history.Items, BatteryMoment{At: row.Minute.UTC(), Level: int(row.Level), Charging: row.Charging, Holding: row.Holding})
	}
	return &core.Output[BatteryHistory]{Body: history}, nil
}
