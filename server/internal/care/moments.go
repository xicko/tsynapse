package care

import (
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/wording"
)

func (s *Service) TellMoments(tell core.TellMoment) {
	s.tellRules = tell
}

func (s *Service) Labels() map[string]wording.Text {
	labels := make(map[string]wording.Text, len(s.checks))
	for _, check := range s.checks {
		labels[check.Kind] = check.Label
	}
	return labels
}
