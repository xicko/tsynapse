package agent

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	compactMessage  = "/compact"
	shortenedDetail = "the conversation was shortened to make space"
	compactFailed   = "failed"
)

func (s *session) room(used, size int64) {
	if used < 0 || size <= 0 {
		return
	}
	room := nodelink.AgentRoom{Used: min(used, size), Size: size}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.ending != "" || s.told.Size == size && share(s.told) == share(room) {
		return
	}
	s.told = room
	s.add(nodelink.AgentEvent{Kind: "state", Room: &room}, true)
}

func share(room nodelink.AgentRoom) int64 {
	return room.Used * 100 / room.Size
}

func (s *session) tells(detail string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.add(nodelink.AgentEvent{Kind: "state", Detail: detail}, true)
}

type claudeUsage struct {
	Input   int64 `json:"input_tokens"`
	Read    int64 `json:"cache_read_input_tokens"`
	Created int64 `json:"cache_creation_input_tokens"`
	Output  int64 `json:"output_tokens"`
}

type claudeRoom struct {
	model string
	used  int64
	size  int64
}

func (r *claudeRoom) spend(model string, usage *claudeUsage) {
	if usage == nil || usage.Input+usage.Read+usage.Created == 0 {
		return
	}
	r.model = model
	r.used = usage.Input + usage.Read + usage.Created + usage.Output
}

func (r *claudeRoom) measure(models map[string]claudeModelUse) {
	for name, use := range models {
		if use.Window > 0 && (len(models) == 1 || withoutExtension(name) == r.model) {
			r.size = use.Window
		}
	}
}

type claudeModelUse struct {
	Window int64 `json:"contextWindow"`
}

func (r *claudeRoom) tell(report reporter) {
	if r.used > 0 && r.size > 0 {
		report.room(r.used, r.size)
	}
}

func (c *claudeConversation) compacted(line []byte) {
	var told struct {
		Details struct {
			After *int64 `json:"post_tokens"`
		} `json:"compact_metadata"`
	}
	if json.Unmarshal(line, &told) != nil {
		return
	}
	c.report.tells(shortenedDetail)
	if told.Details.After != nil {
		c.room.used = *told.Details.After
		c.room.tell(c.report)
	}
}

func (c *claudeConversation) tellsStatus(line []byte) {
	var told struct {
		Result string `json:"compact_result"`
		Reason string `json:"compact_error"`
	}
	if json.Unmarshal(line, &told) == nil && told.Result == compactFailed {
		c.report.problem(strings.TrimSpace(fmt.Sprintf("the conversation could not be shortened. %s", told.Reason)))
	}
}

func (p prompt) isCompaction() bool {
	return strings.TrimSpace(p.text) == compactMessage && len(p.attached) == 0
}

func (c *codexConversation) compact() {
	c.busy, c.compacting = true, true
	c.call("thread/compact/start", map[string]any{"threadId": c.threadID}, func(_ json.RawMessage, failure error) {
		if failure == nil {
			return
		}
		c.run.report.problem(fmt.Sprintf("the conversation could not be shortened. %s", failure))
		c.compacted()
		c.advance()
		c.rest()
	})
}

func (c *codexConversation) compacted() {
	if c.compacting {
		c.busy, c.compacting = false, false
	}
}

func (c *codexConversation) spends(params json.RawMessage) {
	var told struct {
		Usage struct {
			Last struct {
				Total int64 `json:"totalTokens"`
			} `json:"last"`
			Window int64 `json:"modelContextWindow"`
		} `json:"tokenUsage"`
	}
	if json.Unmarshal(params, &told) == nil {
		c.run.report.room(told.Usage.Last.Total, told.Usage.Window)
	}
}
