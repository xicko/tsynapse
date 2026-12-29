package agents

import (
	"encoding/binary"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	limitNote    = "the usage limit is reached"
	longestReset = 8 * 24 * time.Hour
	sameReset    = 10 * time.Minute
	spreadOver   = 2 * time.Minute
)

type limitPush struct {
	nodeID   string
	provider string
}

type limitPushes struct {
	mutex sync.Mutex
	told  map[limitPush]time.Time
}

func (l *limitPushes) isNews(session store.AgentSession, resets time.Time) bool {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	key := limitPush{nodeID: session.NodeID, provider: session.Provider}
	if told, known := l.told[key]; known && resets.Sub(told).Abs() < sameReset {
		return false
	}
	if l.told == nil {
		l.told = map[limitPush]time.Time{}
	}
	l.told[key] = resets
	return true
}

func (c *change) heedLimit(event nodelink.AgentEvent) {
	if event.State != stateWorking && event.State != stateIdle {
		return
	}
	if event.WaitsUntil == nil || event.WaitsUntil.Sub(c.now) > longestReset {
		if c.session.Continues == continuesLimit {
			c.goOnNever()
		}
		return
	}
	resets := event.WaitsUntil.UTC().Truncate(time.Second)
	if event.State == stateWorking {
		c.add(store.CreateAgentEventsParams{Kind: kindState, Body: stateWorking, Detail: limitNote, At: c.moment(event.At)})
	}
	c.session.Continues, c.session.ContinueAt, c.session.ContinueTold = continuesLimit, &resets, false
	c.outcome = outcome{}
	c.limited = true
}

func isHeld(session store.AgentSession, now time.Time) bool {
	return session.Continues == continuesLimit && session.ContinueAt != nil && now.Before(*session.ContinueAt)
}

func wasHandedFor(session store.AgentSession, now time.Time) bool {
	return session.HandedFor != nil && now.Before(*session.HandedFor)
}

func dueAt(session store.AgentSession) time.Time {
	if session.Continues != continuesLimit {
		return *session.ContinueAt
	}
	spread := binary.BigEndian.Uint32(session.ID[len(session.ID)-4:]) % uint32(spreadOver/time.Second)
	return session.ContinueAt.Add(time.Duration(spread) * time.Second)
}

func limitMessageID(session store.AgentSession) string {
	return uuid.NewSHA1(session.ID, []byte(session.ContinueAt.UTC().Format(time.RFC3339))).String()
}

func limitOutcome(resets, now time.Time) outcome {
	return outcome{text: waitsOutcome, then: wording.Say("because the usage limit is reached. It continues by itself in about %s", roughly(resets.Sub(now)))}
}

func roughly(wait time.Duration) wording.Text {
	switch {
	case wait >= 36*time.Hour:
		return wording.Say("%d days", countOf(wait, 24*time.Hour))
	case wait >= 90*time.Minute:
		return wording.Say("%d hours", countOf(wait, time.Hour))
	default:
		minutes := countOf(wait, time.Minute)
		return wording.Counted(minutes, wording.Say("1 minute"), wording.Say("%d minutes", minutes))
	}
}

func countOf(wait, unit time.Duration) int64 {
	return max(1, int64(wait.Round(unit)/unit))
}
