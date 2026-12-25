package push

import (
	"context"

	"github.com/xicko/tsynapse/server/internal/core"
)

func (s *Service) Ways(ctx context.Context) []core.PushWay {
	settings := s.dependencies.Config
	var ways []core.PushWay
	if settings.FCMCredentialsFile != "" {
		ways = append(ways, s.outcomes.of(providerFCM).asWay("Firebase"))
	}
	if settings.NtfyURL != "" && settings.NtfyTopic != "" {
		ways = append(ways, s.outcomes.of(providerNtfy).asWay("ntfy"))
	}
	connected, err := s.barks(ctx, "")
	if err != nil {
		s.dependencies.Logger.WarnContext(ctx, "the state of the hub leaves out Bark", "error", err)
	}
	if len(connected) > 0 {
		ways = append(ways, s.outcomes.of(providerBark).asWay("Bark"))
	}
	return ways
}

func (o outcome) asWay(name string) core.PushWay {
	way := core.PushWay{Name: name, State: core.WayWorks, WorkedAt: o.workedAt}
	switch {
	case o.at.IsZero():
		way.State = core.WayUnknown
	case o.refused:
		way.State = core.WayRefused
	case o.failures > 0:
		way.State = core.WayFails
	}
	return way
}
