package agent

import (
	"cmp"
	"context"
	"encoding/json"
	"strings"
)

type codexPlan struct {
	settings *codexSettings
	text     string
	withdraw context.CancelFunc
}

type codexSettings struct {
	Model   string          `json:"model"`
	Effort  json.RawMessage `json:"reasoningEffort"`
	Sandbox json.RawMessage `json:"sandbox"`
}

func (c *codexConversation) planSettings(opened json.RawMessage) *codexSettings {
	var settings codexSettings
	if !c.run.isPlanning() || json.Unmarshal(opened, &settings) != nil {
		return nil
	}
	return &settings
}

func (s codexSettings) effortOr(chosen string) any {
	if chosen != "" {
		return chosen
	}
	return s.Effort
}

func (c *codexConversation) guide(params map[string]any) {
	c.plan.text = ""
	settings := c.plan.settings
	if settings == nil {
		return
	}
	mode := "default"
	switch {
	case c.run.isPlanning():
		mode = "plan"
		params["sandboxPolicy"] = map[string]string{"type": codexSandboxes["read-only"]}
	case !c.hasNewPolicy:
		params["sandboxPolicy"] = settings.Sandbox
	}
	params["collaborationMode"] = map[string]any{"mode": mode, "settings": map[string]any{
		"model": cmp.Or(c.chosen.model, settings.Model), "reasoning_effort": settings.effortOr(c.chosen.effort), "developer_instructions": nil,
	}}
}

func (c *codexConversation) notePlan(threadID string, encoded json.RawMessage) {
	var item codexItem
	if !c.run.isPlanning() || !c.isOwnTurn(threadID) || json.Unmarshal(encoded, &item) != nil || item.Type != "plan" {
		return
	}
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.plan.text = item.Text
}

func (c *codexConversation) supersede() {
	if c.plan.withdraw != nil {
		c.plan.withdraw()
		c.plan.withdraw = nil
	}
}

func (c *codexConversation) presents() {
	plan := c.plan.text
	c.plan.text = ""
	if !c.run.isPlanning() || strings.TrimSpace(plan) == "" || len(c.queue) > 0 || c.busy {
		return
	}
	ctx, withdraw := context.WithCancel(context.Background())
	c.plan.withdraw = withdraw
	go func() {
		defer withdraw()
		decision := c.run.decide(ctx, planAsking(plan))
		c.mutex.Lock()
		defer c.mutex.Unlock()
		if decision.Allowed {
			c.run.mayChange()
			c.hasNewPolicy = c.hasNewPolicy || c.chosen.policy == policyAuto
		}
		if ctx.Err() != nil {
			return
		}
		c.plan.withdraw = nil
		switch {
		case decision.Allowed:
			c.queue = append(c.queue, prompt{text: planApproved})
		case !decision.Expired && decision.Reason != "":
			c.queue = append(c.queue, prompt{text: replan(decision.Reason)})
		}
		c.advance()
		c.rest()
	}()
}
