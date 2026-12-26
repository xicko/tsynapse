package devices

import (
	"context"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices/store"
	"github.com/xicko/tsynapse/server/internal/identity"
)

func (s *Service) TellMoments(tell core.TellMoment) {
	s.tell = tell
}

func (s *Service) MayFollow(ctx context.Context, deviceID string) error {
	caller, _ := identity.FromContext(ctx)
	return s.requireOwnPhone(ctx, caller, deviceID)
}

func (s *Service) tellAll(moments []core.Moment) {
	for _, moment := range moments {
		s.tell(moment)
	}
}

func onAndOff(before, after map[string]sighting, observed []store.Device) []core.Moment {
	var moments []core.Moment
	for _, device := range observed {
		previous, isKnown := before[device.ID]
		current := after[device.ID]
		if !isKnown || current.settled == previous.settled || current.asked.isRestart() || device.KeyExpired {
			continue
		}
		kind := core.MomentDeviceOff
		if current.settled {
			kind = core.MomentDeviceOn
		}
		moments = append(moments, core.Moment{Kind: kind, DeviceID: device.ID})
	}
	return moments
}

func comingOrLeaving(previous, current store.DevicePresence) (core.MomentKind, bool) {
	if previous.State == "" || !hasMoved(previous, current) {
		return "", false
	}
	if current.State == string(stateHome) {
		return core.MomentHome, true
	}
	return core.MomentAway, true
}
