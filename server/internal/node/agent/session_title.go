package agent

import (
	"encoding/json"
	"strings"
	"unicode/utf8"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	titleLimit     = 80
	titleReadsFrom = 4000
)

type claudeNaming struct {
	said      string
	isSettled bool
}

func (c *claudeConversation) titleFrom(text string) {
	if c.run.titles && !isCommand(text) {
		c.title.said = strings.TrimSpace(text)
	}
}

func (c *claudeConversation) askTitle() {
	c.mutex.Lock()
	said := c.title.said
	isWanted := c.run.titles && !c.title.isSettled && said != ""
	c.title.said = ""
	c.mutex.Unlock()
	if !isWanted {
		return
	}
	order := map[string]any{"subtype": "generate_session_title", "description": shorten.First(said, titleReadsFrom), "persist": false}
	_ = c.ask(order, func(answer json.RawMessage, refusal error) {
		var told struct {
			Title string `json:"title"`
		}
		isRead := refusal == nil && json.Unmarshal(answer, &told) == nil
		c.mutex.Lock()
		defer c.mutex.Unlock()
		if c.title.isSettled {
			return
		}
		c.title.isSettled = !isRead || told.Title != ""
		if told.Title != "" {
			c.report.titled(told.Title)
		}
	})
}

func (s *session) titled(text string) {
	text = strings.Join(strings.Fields(strings.Map(withoutHidden, text)), " ")
	if text != "" && utf8.RuneCountInString(text) <= titleLimit {
		s.add(nodelink.AgentEvent{Kind: "state", SuggestedTitle: text}, true)
	}
}
