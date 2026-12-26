package agent

import (
	"encoding/json"

	"github.com/xicko/tsynapse/server/internal/livetext"
)

const claudeStillChecks = "checking"

type claudeChecks struct {
	live liveText
	open map[string]string
}

func (c *claudeChecks) follow(line []byte) {
	var told struct {
		Status string `json:"status"`
		Call   string `json:"tool_use_id"`
	}
	if json.Unmarshal(line, &told) != nil || told.Call == "" {
		return
	}
	if told.Status != claudeStillChecks {
		c.end(told.Call)
		return
	}
	if _, isOpen := c.open[told.Call]; !isOpen {
		c.open[told.Call] = c.live.opens(livetext.Checking, "")
	}
}

func (c *claudeChecks) end(call string) {
	if block, isOpen := c.open[call]; isOpen {
		delete(c.open, call)
		c.live.drops(block)
	}
}

func (c *claudeChecks) leave() {
	for call := range c.open {
		c.end(call)
	}
}
