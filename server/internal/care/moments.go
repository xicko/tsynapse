package care

import "github.com/xicko/tsynapse/server/internal/core"

func (s *Service) TellMoments(tell core.TellMoment) {
	s.tellRules = tell
}

func (s *Service) Labels() map[string]string {
	labels := make(map[string]string, len(s.checks))
	for _, check := range s.checks {
		labels[check.Kind] = check.Label.String()
	}
	return labels
}
