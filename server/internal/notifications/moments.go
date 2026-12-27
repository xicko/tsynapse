package notifications

import "github.com/xicko/tsynapse/server/internal/core"

func (s *Service) TellMoments(tell core.TellMoment) {
	s.tell = tell
}

func (s *Service) tellMoments(deviceID string, originals []arrival) {
	for _, item := range originals {
		content := item.content
		if s.now().Sub(content.PostedAt) > tooLateToRing {
			continue
		}
		s.tell(core.Moment{
			Kind:     core.MomentMessage,
			DeviceID: deviceID,
			AppID:    s.aliases.appOf(content.Platform, content.AppID),
			Texts:    []string{content.Title, content.Body, content.Conversation},
		})
	}
}
