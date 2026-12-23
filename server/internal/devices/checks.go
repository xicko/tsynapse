package devices

import "github.com/xicko/tsynapse/server/internal/core"

func (s *Service) Checks() []core.Check {
	return []core.Check{
		{Kind: keyKind, Label: "A Tailscale key expires", Once: true, Look: s.lookAtKeys},
		{Kind: silenceKind, Label: "The app on a phone was stopped", Look: s.lookAtSilence},
		{Kind: tailnetKind, Label: "The hub does not see the tailnet", Look: s.lookAtTailnet},
	}
}
