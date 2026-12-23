package push

import (
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/gathering"
)

const (
	nudgeCategory   = "nudge"
	nudgeKey        = "nudge"
	aboutFiles      = "files"
	nudgeUsefulFor  = 7 * 24 * time.Hour
	nudgeMessageKey = "nudge:" + aboutFiles
)

type nudged struct {
	last time.Time
}

type nudges struct {
	now      func() time.Time
	between  time.Duration
	gatherer *gathering.Gatherer[nudged]
}

func newNudges(between time.Duration, now func() time.Time, send func(deviceID string, outgoing message)) *nudges {
	made := &nudges{now: now, between: between}
	made.gatherer = gathering.New(gathering.Pace{Longest: between, Keep: between}, func(deviceID string, tally *nudged) {
		tally.last = made.now()
		if outgoing, isNamed := made.compose(); isNamed {
			send(deviceID, outgoing)
		}
	})
	return made
}

func (n *nudges) to(deviceID string) {
	n.gatherer.Add(deviceID, func(tally *nudged) time.Duration {
		if tally.last.IsZero() {
			return 0
		}
		return n.between - n.now().Sub(tally.last)
	})
}

func (n *nudges) compose() (message, bool) {
	id, err := uuid.NewV7()
	if err != nil {
		return message{}, false
	}
	return message{id: id.String(), Message: core.Message{
		Category:  nudgeCategory,
		Key:       nudgeMessageKey,
		Urgent:    true,
		ExpiresAt: n.now().Add(nudgeUsefulFor),
		Data:      map[string]string{nudgeKey: aboutFiles},
	}}, true
}

func (s *Service) Nudge(deviceID string) {
	if deviceID == "" || !s.configured() {
		return
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.stopped {
		return
	}
	s.nudged = append(s.nudged, deviceID)
	signal(s.arrived)
}

func (s *Service) takeNudged() []string {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	deviceIDs := s.nudged
	s.nudged = nil
	return deviceIDs
}

func (c *courier) nudge(deviceIDs []string) {
	if c.fcm == nil {
		return
	}
	for _, deviceID := range deviceIDs {
		c.nudges.to(deviceID)
	}
}
