//go:build darwin || linux

package agenttest

import (
	"context"
	"encoding/json"
	"errors"
)

type timed interface {
	fires(prompt string)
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

func fire(actor actor, prompt string) {
	setting, able := actor.(timed)
	if !able {
		must(errors.New("this agent has no timers"))
	}
	setting.fires(prompt)
}

func (c *fakeClaude) fires(prompt string) {
	go func() {
		awaitSignal(backgroundFile)
		message := claudeUserMessage{Type: "user", fires: true}
		message.Message.Content = claudeContent(prompt)
		c.input <- message
	}()
}

func (c *fakeClaude) begins(prompt string) bool {
	c.emit(map[string]any{"type": "system", "subtype": "session_state_changed", "state": "running"})
	c.emit(map[string]any{"type": "command_lifecycle", "state": "started", "wakeup_source": "loop_wakeup"})
	c.emit(map[string]any{"type": "system", "subtype": "init", "claude_code_version": ClaudeVersion, "permissionMode": c.dial().Mode, "model": c.dial().model()})
	if c.submits(prompt) {
		return true
	}
	c.emit(map[string]any{"type": "system", "subtype": "informational", "content": "UserPromptSubmit operation blocked by hook"})
	c.result(map[string]any{"subtype": "success", "is_error": false, "result": "UserPromptSubmit operation blocked by hook"})
	c.emit(map[string]any{"type": "system", "subtype": "session_state_changed", "state": "idle"})
	return false
}

func (c *fakeClaude) submits(prompt string) bool {
	hook := c.hookFor("UserPromptSubmit")
	if hook == nil {
		return true
	}
	content, isTaken := hook.post(context.Background(), map[string]any{"session_id": c.sessionID, "hook_event_name": "UserPromptSubmit", "prompt": prompt})
	if !isTaken {
		must(errors.New("the hook for a prompt failed"))
	}
	var told struct {
		Decision string `json:"decision"`
	}
	if len(content) > 0 {
		must(json.Unmarshal(content, &told))
	}
	return told.Decision != "block"
}
