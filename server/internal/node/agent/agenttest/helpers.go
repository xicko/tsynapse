//go:build darwin || linux

package agenttest

import (
	"encoding/json"
	"errors"
)

const (
	HelperTask   = "Read settings.json and report"
	HelperAnswer = "the settings are empty"

	helperThread = "thr_reader"
	helperCall   = "toolu_reader"
	helperRun    = "agent_reader"
)

type delegator interface {
	delegate()
}

func delegate(actor actor) {
	able, isAble := actor.(delegator)
	if !isAble {
		must(errors.New("this agent has no helpers"))
	}
	able.delegate()
}

func (c *fakeClaude) helperTells(role string, block map[string]any) {
	c.emit(map[string]any{
		"type": role, "parent_tool_use_id": helperCall, "subagent_type": "Explore", "task_description": "Read the settings",
		"message": map[string]any{"role": role, "model": helperModel, "content": []any{block}},
	})
}

func (c *fakeClaude) delegate() {
	task := map[string]any{"task_id": helperRun, "task_type": "local_agent", "description": "Read the settings"}
	c.assistant(map[string]any{"type": "tool_use", "id": helperCall, "name": "Agent", "input": map[string]any{
		"description": "Read the settings", "prompt": HelperTask, "subagent_type": "Explore",
	}})
	c.emit(map[string]any{"type": "system", "subtype": "background_tasks_changed", "tasks": []any{task}})
	c.emit(map[string]any{
		"type": "system", "subtype": "task_started", "task_id": helperRun, "tool_use_id": helperCall, "description": "Read the settings",
		"subagent_type": "Explore", "is_backgrounded": true, "task_type": "local_agent", "prompt": HelperTask,
	})
	launched := map[string]any{"type": "tool_result", "tool_use_id": helperCall, "content": "Async agent launched successfully."}
	c.emit(map[string]any{
		"type": "user", "parent_tool_use_id": nil, "message": map[string]any{"role": "user", "content": []any{launched}},
		"tool_use_result": map[string]any{"isAsync": true, "status": "async_launched", "agentId": helperRun},
	})
	go func() {
		input := json.RawMessage(`{"command":"cat settings.json"}`)
		c.helperTells("assistant", map[string]any{"type": "tool_use", "id": "toolu_cat", "name": "Bash", "input": input})
		allowed, reason := c.permitted(claudeAsked{tool: "Bash", useID: "toolu_cat", input: input, helper: helperRun, kind: "Explore"})
		c.helperTells("user", map[string]any{"type": "tool_result", "tool_use_id": "toolu_cat", "content": "{}" + reason, "is_error": !allowed})
		awaitSignal(backgroundFile)
		c.helperTells("assistant", map[string]any{"type": "text", "text": HelperAnswer})
		c.emit(map[string]any{"type": "system", "subtype": "background_tasks_changed", "tasks": []any{}})
		c.emit(map[string]any{
			"type": "system", "subtype": "task_notification", "task_id": helperRun, "tool_use_id": helperCall, "status": "completed", "summary": HelperAnswer,
		})
	}()
}

func (c *fakeCodex) helperTells(method string, params map[string]any) {
	params["threadId"] = helperThread
	c.send(map[string]any{"method": method, "params": params})
}

func (c *fakeCodex) delegate() {
	spawn := func(status string, receivers ...any) map[string]any {
		return map[string]any{
			"type": "collabAgentToolCall", "id": "item_spawn", "tool": "spawnAgent", "status": status, "senderThreadId": c.threadID,
			"receiverThreadIds": append([]any{}, receivers...), "prompt": HelperTask, "agentsStates": map[string]any{},
		}
	}
	c.item("item/started", spawn("inProgress"))
	c.item("item/completed", spawn("completed", helperThread))
	c.helperTells("turn/started", map[string]any{"turn": map[string]any{"id": "turn_reader", "status": "inProgress"}})
	command := func(status string) map[string]any {
		return map[string]any{"item": map[string]any{
			"type": "commandExecution", "id": "item_cat", "command": "cat settings.json", "cwd": c.limits.Folder, "status": status, "aggregatedOutput": "{}",
		}}
	}
	c.helperTells("item/started", command("inProgress"))
	c.helperTells("item/completed", command("completed"))
	go func() {
		awaitSignal(backgroundFile)
		c.helperTells("item/completed", map[string]any{"item": map[string]any{"type": "agentMessage", "id": "msg_reader", "text": HelperAnswer}})
		c.helperTells("turn/completed", map[string]any{"turn": map[string]any{"id": "turn_reader", "status": "completed"}})
	}()
}
