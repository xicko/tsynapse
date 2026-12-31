package push

import (
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/gathering"
	"github.com/xicko/tsynapse/server/internal/poke"
)

const (
	nudgeKey = "nudge"
)

type nudgeKind struct {
	urgent    bool
	givesWay  bool
	usefulFor time.Duration
}

var nudgeKinds = map[core.NudgeAbout]nudgeKind{
	core.NudgeFiles:     {urgent: true, usefulFor: 7 * 24 * time.Hour},
	core.NudgeClipboard: {givesWay: true, usefulFor: 10 * time.Minute},
	core.NudgeAnswers:   {urgent: true, usefulFor: 20 * time.Second},
	core.NudgeOffers:    {urgent: true, usefulFor: 5 * time.Minute},
	core.NudgeLock:      {urgent: true, usefulFor: 28 * 24 * time.Hour},
	core.NudgeOnlookers: {urgent: true, usefulFor: 10 * time.Minute},

	core.NudgeMockLocation: {urgent: true, usefulFor: 24 * time.Hour},
}

type nudge struct {
	deviceID string
	about    core.NudgeAbout
}

type nudged struct {
	last time.Time
}

type nudges struct {
	about    core.NudgeAbout
	now      func() time.Time
	between  time.Duration
	gatherer *gathering.Gatherer[nudged]
}

func newNudges(about core.NudgeAbout, between time.Duration, now func() time.Time, send func(deviceID string, outgoing message)) *nudges {
	made := &nudges{about: about, now: now, between: between}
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
	kind := nudgeKinds[n.about]
	return message{id: id.String(), Message: core.Message{
		Category:  core.CategoryNudge,
		Key:       string(core.CategoryNudge) + ":" + string(n.about),
		Urgent:    kind.urgent,
		GivesWay:  kind.givesWay,
		ExpiresAt: n.now().Add(kind.usefulFor),
		Data:      map[string]string{nudgeKey: string(n.about)},
	}}, true
}

func isAbout(outgoing message, about core.NudgeAbout) bool {
	return outgoing.Category == core.CategoryNudge && outgoing.Data[nudgeKey] == string(about)
}

func (s *Service) Nudge(deviceID string, about core.NudgeAbout) {
	if deviceID == "" || !s.configured() {
		return
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.stopped {
		return
	}
	s.nudged = append(s.nudged, nudge{deviceID: deviceID, about: about})
	poke.Send(s.arrived)
}

func (s *Service) takeNudged() []nudge {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	taken := s.nudged
	s.nudged = nil
	return taken
}

func (c *courier) nudge(waiting []nudge) {
	if c.fcm == nil {
		return
	}
	for _, one := range waiting {
		if kind, isKnown := c.nudges[one.about]; isKnown {
			kind.to(one.deviceID)
		}
	}
}

func (c *courier) endNudges() {
	for _, kind := range c.nudges {
		kind.gatherer.End()
	}
}
