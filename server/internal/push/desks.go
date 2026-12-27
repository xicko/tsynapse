package push

import (
	"context"
	"slices"

	"github.com/xicko/tsynapse/server/internal/core"
)

func (s *Service) isSeenAtADesk(ctx context.Context, outgoing core.Message, isAnnounced bool) bool {
	isOnComputers := canWaitAtADesk(outgoing) && (isAnnounced || !outgoing.OnlyPushed)
	shows := func(deviceID string) bool {
		return slices.Contains(outgoing.AlreadyShownOn, deviceID) || isOnComputers && deviceID != outgoing.ExcludeDeviceID
	}
	if !slices.ContainsFunc(s.dependencies.Devices.QuietingPhones(), shows) {
		return false
	}
	settings, err := s.dependencies.Settings.Current(ctx)
	if err != nil {
		s.dependencies.Logger.Warn("a message rings although a computer is in use", "key", outgoing.Key, "error", err)
		return false
	}
	return settings.QuietWhileInUse
}

func canWaitAtADesk(outgoing core.Message) bool {
	return outgoing.OnComputers || outgoing.OnlyPushed && !outgoing.Urgent && outgoing.Category != core.CategoryProblems
}
