//go:build darwin || linux

package agenttest

import (
	"context"
	"encoding/json"
	"errors"
)

type timed interface {
	timer(told json.RawMessage)
}

func setTimer(actor actor, told string) {
	setting, able := actor.(timed)
	if !able {
		must(errors.New("this agent has no timers"))
	}
	setting.timer(json.RawMessage(told))
}

func (c *fakeClaude) timer(told json.RawMessage) {
	c.timers = append(c.timers, told)
}

func (c *fakeClaude) tellTimers() {
	hook := c.hookFor("Stop")
	if hook == nil || c.isInterrupted() || c.ended {
		return
	}
	if c.timers == nil {
		c.timers = []json.RawMessage{}
	}
	if _, isTaken := hook.post(context.Background(), map[string]any{"session_id": c.sessionID, "hook_event_name": "Stop", "session_crons": c.timers}); !isTaken {
		must(errors.New("the hook for the end of a turn failed"))
	}
}
