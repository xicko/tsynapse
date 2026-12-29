//go:build darwin || linux

package agenttest

import (
	"errors"
	"testing"
)

const backgroundFile = "background-done"

func FinishBackground(t *testing.T, folder string) {
	t.Helper()
	give(t, folder, backgroundFile)
}

type sleeper interface {
	wakes(script string)
}

func wake(actor actor, script string) {
	sleeping, able := actor.(sleeper)
	if !able {
		must(errors.New("this agent begins nothing by itself"))
	}
	sleeping.wakes(script)
}

func (c *fakeClaude) wakes(script string) {
	c.holds = true
	go func() {
		awaitSignal(backgroundFile)
		message := claudeUserMessage{Type: "user"}
		message.Message.Content = claudeContent(script)
		c.input <- message
	}()
}

func (c *fakeCodex) wakes(script string) {
	go func() {
		awaitSignal(backgroundFile)
		c.mutex.Lock()
		defer c.mutex.Unlock()
		c.beginTurn(script, "")
	}()
}

func (c *fakeClaude) background() {
	watcher := map[string]any{"task_id": "watcher", "task_type": "monitor", "description": "watch", "ambient": true}
	task := map[string]any{"task_id": "import", "task_type": "local_bash", "description": "import"}
	c.emit(map[string]any{"type": "system", "subtype": "task_started", "task_id": "import", "description": "import", "is_backgrounded": true})
	c.emit(map[string]any{"type": "system", "subtype": "background_tasks_changed", "tasks": []any{watcher, task}})
	go func() {
		awaitSignal(backgroundFile)
		c.emit(map[string]any{"type": "system", "subtype": "task_notification", "task_id": "import", "status": "completed"})
		c.emit(map[string]any{"type": "system", "subtype": "background_tasks_changed", "tasks": []any{watcher}})
		c.emit(map[string]any{"type": "system", "subtype": "session_state_changed", "state": "running"})
		c.say("the import is done")
		c.emit(map[string]any{"type": "result", "subtype": "success", "is_error": false, "result": "", "origin": map[string]any{"kind": "task-notification"}})
		c.emit(map[string]any{"type": "system", "subtype": "session_state_changed", "state": "idle"})
	}()
}

func (c *fakeCodex) background() {
	item := map[string]any{"type": "commandExecution", "id": "server", "command": "run server", "cwd": c.limits.Folder, "status": "inProgress"}
	c.item("item/started", item)
	go func() {
		awaitSignal(backgroundFile)
		c.item("item/completed", map[string]any{"type": "commandExecution", "id": "server", "status": "completed", "aggregatedOutput": "the import is done"})
	}()
}
