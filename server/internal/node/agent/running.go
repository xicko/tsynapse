package agent

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const extendedMark = "["

func (s *session) runs(model, effort string) {
	if len(model) > nameLimit || !modelPattern.MatchString(model) {
		return
	}
	if !effortPattern.MatchString(effort) {
		effort = ""
	}
	running := nodelink.AgentRunning{Model: model, Effort: effort}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.ending != "" || s.running == running {
		return
	}
	s.running = running
	s.add(nodelink.AgentEvent{Kind: "state", Running: &running}, true)
}

func (s *session) forgetRunning() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.running = nodelink.AgentRunning{}
}

type claudeRunning struct {
	model    string
	effort   string
	chosen   choices
	isAsking bool
	isMute   bool
}

func (c *claudeConversation) begins(line []byte) {
	var told struct {
		Parent *string         `json:"parent_tool_use_id"`
		Model  string          `json:"model"`
		Effort json.RawMessage `json:"effort"`
	}
	if json.Unmarshal(line, &told) != nil || told.Parent != nil || !modelPattern.MatchString(told.Model) {
		return
	}
	isOther := told.Model != c.running.model
	if isOther {
		c.running.model, c.running.effort = told.Model, ""
	}
	if told.Effort == nil {
		c.askEffort()
	} else {
		c.running.effort, c.running.chosen = claudeEffort(told.Effort), c.choices()
	}
	c.tellsRunning(isOther)
}

func (c *claudeConversation) runsOn(model string) {
	if !modelPattern.MatchString(model) {
		return
	}
	isOther := withoutExtension(model) != withoutExtension(c.running.model)
	if isOther {
		c.running.model, c.running.effort = model, ""
	}
	if isOther || c.running.chosen != c.choices() {
		c.askEffort()
	}
	c.tellsRunning(isOther)
}

func (c *claudeConversation) tellsRunning(isOther bool) {
	if isOther || !c.running.isAsking {
		c.report.runs(c.running.model, c.running.effort)
	}
}

func (c *claudeConversation) askEffort() {
	c.running.chosen = c.choices()
	if c.running.isMute {
		c.running.effort = ""
		return
	}
	model := c.running.model
	c.running.isAsking = c.ask(map[string]any{"subtype": "get_settings"}, func(answer json.RawMessage, failure error) {
		var told struct {
			Applied struct {
				Effort json.RawMessage `json:"effort"`
			} `json:"applied"`
		}
		if model != c.running.model {
			return
		}
		c.running.isMute = failure != nil || json.Unmarshal(answer, &told) != nil || told.Applied.Effort == nil
		c.running.isAsking, c.running.effort = false, claudeEffort(told.Applied.Effort)
		c.report.runs(c.running.model, c.running.effort)
	}) == nil
}

func withoutExtension(model string) string {
	plain, _, _ := strings.Cut(model, extendedMark)
	return plain
}

func claudeEffort(told json.RawMessage) string {
	if bytes.Equal(told, []byte("null")) {
		return nodelink.AgentWithoutEffort
	}
	var effort string
	if json.Unmarshal(told, &effort) != nil {
		return ""
	}
	return effort
}

func (c *codexConversation) opensWith(opened json.RawMessage) {
	var told struct {
		Model  string `json:"model"`
		Effort string `json:"reasoningEffort"`
	}
	if json.Unmarshal(opened, &told) == nil {
		c.uses = nodelink.AgentRunning{Model: told.Model, Effort: told.Effort}
		c.tellsRunning()
	}
}

func (c *codexConversation) expects(params map[string]any) {
	if model, isNew := params["model"].(string); isNew {
		c.uses = nodelink.AgentRunning{Model: model}
	}
	if effort, isChosen := params["effort"].(string); isChosen {
		c.uses.Effort = effort
	}
}

func (c *codexConversation) settled(params json.RawMessage) {
	var told struct {
		Settings struct {
			Model  string `json:"model"`
			Effort string `json:"effort"`
		} `json:"threadSettings"`
	}
	if json.Unmarshal(params, &told) == nil && told.Settings.Model != "" {
		c.uses = nodelink.AgentRunning{Model: told.Settings.Model, Effort: told.Settings.Effort}
		c.tellsRunning()
	}
}

func (c *codexConversation) rerouted(params json.RawMessage) {
	var told struct {
		Model string `json:"toModel"`
	}
	if json.Unmarshal(params, &told) == nil {
		c.run.report.runs(told.Model, c.uses.Effort)
	}
}

func (c *codexConversation) tellsRunning() {
	if c.uses.Model != "" {
		c.run.report.runs(c.uses.Model, c.uses.Effort)
	}
}
