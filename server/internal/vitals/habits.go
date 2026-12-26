package vitals

import (
	"context"
	"fmt"
	"time"

	"github.com/xicko/tsynapse/server/internal/vitals/store"
)

const (
	knownAtLeast  = 3 * 24 * time.Hour
	nearlyAllTime = 0.95
)

func (s *Service) WasAlwaysOn(ctx context.Context, deviceID string, until time.Time) (bool, error) {
	counted, err := s.queries.CountMinutes(ctx, store.CountMinutesParams{DeviceID: deviceID, After: until.Add(-keepFor), Until: until})
	if err != nil {
		return false, fmt.Errorf("count the minutes of a computer: %w", err)
	}
	known := until.Sub(counted.Since)
	return known >= knownAtLeast && float64(counted.Minutes) >= nearlyAllTime*known.Minutes(), nil
}
