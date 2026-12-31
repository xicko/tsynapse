package mocklocations

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/geography"
	"github.com/xicko/tsynapse/server/internal/mocklocations/store"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	startConsent  = "mock-location.start"
	changeConsent = "mock-location.change"
	longerConsent = "mock-location.longer"

	changesLast  = time.Hour
	kmhPerMeters = 3.6
)

func (s *Service) needPhoneToStart(ctx context.Context, deviceID string, wanted wish) error {
	return s.dependencies.Consents.Need(ctx, core.Consent{
		Kind: startConsent, Subject: []any{deviceID, wanted.points, wanted.metersPerSecond, wanted.repeat, wanted.lasts},
		Says:   wording.Say("Set a mock location on %s, which keeps tsynapse as its app for mock locations afterwards", s.nameOf(ctx, deviceID)),
		Detail: detailOf(wanted),
	})
}

func detailOf(wanted wish) string {
	first, last := wanted.points[0], wanted.points[len(wanted.points)-1]
	if len(wanted.points) == 1 {
		return fmt.Sprintf("%s\n%s", written(first), wanted.lasts)
	}
	return fmt.Sprintf("%s → %s (%d, %.1f km)\n%s km/h, %s, %s", written(first), written(last), len(wanted.points), geography.Length(wanted.points)/1000,
		strconv.FormatFloat(wanted.metersPerSecond*kmhPerMeters, 'f', 1, 64), wanted.repeat, wanted.lasts)
}

func written(point core.GeoPoint) string {
	return fmt.Sprintf("%.5f, %.5f", point.Latitude, point.Longitude)
}

func (s *Service) needPhoneToChange(ctx context.Context, running store.MockLocation, wanted core.MockLocationChange) error {
	name := s.nameOf(ctx, running.DeviceID)
	if wanted.Lasts != nil {
		return s.dependencies.Consents.Need(ctx, core.Consent{
			Kind: longerConsent, Subject: []any{running.DeviceID, running.FirstRevision, *wanted.Lasts},
			Says: wording.Say("Change how long the mock location of %s lasts", name), Detail: wanted.Lasts.String(),
		})
	}
	return s.dependencies.Consents.Need(ctx, core.Consent{
		Kind: changeConsent, Subject: []any{running.DeviceID, running.FirstRevision}, LastsFor: changesLast,
		Says: wording.Say("Pause the mock location of %s, continue it and change its speed for one hour", name),
	})
}

func (s *Service) nameOf(ctx context.Context, deviceID string) string {
	return core.NameOf(ctx, s.dependencies.Devices, deviceID)
}
