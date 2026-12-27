package devices

import "github.com/xicko/tsynapse/server/internal/core"

func (s *Service) Checks() []core.Check {
	return []core.Check{
		{Kind: keyKind, Label: "A Tailscale key expires", Once: true, Look: s.lookAtKeys},
		{Kind: silenceKind, Label: "The app on a phone was stopped", Look: s.lookAtSilence},
		{Kind: outageKind, Label: "A whole place is offline", Once: true, Look: s.lookAtOutages},
		{Kind: goneKind, Label: "A computer that should be on is gone", Once: true, Look: s.lookAtGone},
		{Kind: tailnetKind, Label: "The hub does not see the tailnet", Look: s.lookAtTailnet},
	}
}
