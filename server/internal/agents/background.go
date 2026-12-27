package agents

import (
	"time"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	lostBackground = "what still ran in the background ended, because tsynapse on the computer restarted"
	mostBackground = 1000
)

func (c *change) countBackground(event nodelink.AgentEvent) {
	switch {
	case event.Background == nil:
	case event.State == "" && event.Detail != "":
		c.loseBackground(shorten.Line(event.Detail, detailLimit), c.moment(event.At))
	default:
		c.session.Background = min(max(*event.Background, 0), mostBackground)
	}
}

func (c *change) loseBackground(reason string, at time.Time) {
	if c.session.Background == 0 {
		return
	}
	c.session.Background = 0
	c.add(store.CreateAgentEventsParams{Kind: kindState, Body: c.session.State, Detail: reason, At: at})
	c.outcome = outcome{text: lostWorkOutcome}
}
