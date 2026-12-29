package devices

import (
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/wording"
)

func (s *Service) Checks() []core.Check {
	return []core.Check{
		{Kind: keyKind, Label: wording.Say("A Tailscale key expires"), Once: true, Look: s.lookAtKeys},
		{Kind: silenceKind, Label: wording.Say("The app on a phone was stopped"), Look: s.lookAtSilence},
		{Kind: outageKind, Label: wording.Say("A whole place is offline"), Once: true, Look: s.lookAtOutages},
		{Kind: goneKind, Label: wording.Say("A computer that should be on is offline"), Once: true, Look: s.lookAtGone},
		{Kind: batteryKind, Label: wording.Say("A battery is nearly empty"), Once: true, AgainEachTime: true, OnlyElsewhere: true, Look: s.lookAtBatteries},
		{Kind: storageKind, Label: wording.Say("The storage of a phone is nearly full"), Look: s.lookAtStorage},
		{Kind: tailnetKind, Label: wording.Say("The hub does not see the tailnet"), Look: s.lookAtTailnet},
	}
}
