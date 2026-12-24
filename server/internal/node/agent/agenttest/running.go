//go:build darwin || linux

package agenttest

import (
	"cmp"
	"errors"
)

const (
	claudeEffort = "medium"
	codexModel   = "gpt-fake"
	codexEffort  = "medium"
	helperModel  = "helper-fake"
)

type replaceable interface {
	turnsInto(model string)
	helper()
}

func replace(actor actor, verb, model string) {
	able, isAble := actor.(replaceable)
	switch {
	case !isAble:
		must(errors.New("the model of this agent cannot be replaced"))
	case verb == "helper":
		able.helper()
	default:
		able.turnsInto(model)
	}
}

func (d claudeDials) model() string {
	return cmp.Or(d.Model, claudeModel)
}

func (d claudeDials) applied() map[string]any {
	return map[string]any{"effective": map[string]any{}, "sources": []any{}, "applied": map[string]any{"model": d.model(), "effort": cmp.Or(d.Effort, claudeEffort)}}
}

func (c *fakeClaude) turnsInto(model string) {
	c.mutex.Lock()
	c.dials.Model = model
	c.mutex.Unlock()
	c.tell("now " + model)
}

func (c *fakeClaude) helper() {
	c.emit(map[string]any{"type": "assistant", "parent_tool_use_id": "toolu_helper", "message": map[string]any{
		"role": "assistant", "model": helperModel, "content": []any{map[string]any{"type": "text", "text": "from a helper"}},
	}})
}

func (d codexDials) thread(threadID string) map[string]any {
	return map[string]any{"threadId": threadID, "threadSettings": map[string]any{
		"model": cmp.Or(d.Model, codexModel), "effort": cmp.Or(d.Effort, codexEffort),
	}}
}

func (c *fakeCodex) tellSettings(before codexDials) {
	if now := c.limits.codexDials; now.Model != before.Model || now.Effort != before.Effort {
		c.emit(map[string]any{"method": "thread/settings/updated", "params": now.thread(c.threadID)})
	}
}

func (c *fakeCodex) turnsInto(model string) {
	c.send(map[string]any{"method": "model/rerouted", "params": map[string]any{
		"threadId": c.threadID, "turnId": c.turnID, "fromModel": cmp.Or(c.limits.Model, codexModel), "toModel": model, "reason": "highRiskCyberActivity",
	}})
}

func (c *fakeCodex) helper() {
	c.send(map[string]any{"method": "thread/settings/updated", "params": codexDials{Model: helperModel}.thread("thr_helper")})
}
