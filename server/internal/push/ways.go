package push

import "github.com/xicko/tsynapse/server/internal/core"

func (s *Service) Ways() []core.PushWay {
	settings := s.dependencies.Config
	var ways []core.PushWay
	if settings.FCMCredentialsFile != "" {
		ways = append(ways, s.outcomes.of(providerFCM).asWay("Firebase"))
	}
	if settings.NtfyURL != "" && settings.NtfyTopic != "" {
		ways = append(ways, s.outcomes.of(providerNtfy).asWay("ntfy"))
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
