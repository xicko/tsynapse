//go:build darwin || linux

package agent

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func runsBehind(count int64) func(nodelink.AgentEvent) bool {
	return func(event nodelink.AgentEvent) bool { return event.Background != nil && *event.Background == count }
}

func TestAnIdleAgentIsKeptWhileItWorksInTheBackground(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, func(executor *Executor) { executor.timing.idle = 50 * time.Millisecond })
			folder := b.computer.Folder("app")
			id := b.start(b.request(name, folder, "background\nsay started"))
			b.waitForState(id, stateIdle)
			b.waitFor(id, "the background work is told", runsBehind(1))
			if b.executor.Busy() == "" {
				t.Fatal("the computer may fall asleep while the agent still runs something")
			}
			time.Sleep(10 * 50 * time.Millisecond)
			agenttest.FinishBackground(t, folder)
			b.waitFor(id, "the result arrives", func(event nodelink.AgentEvent) bool { return event.Text == "the import is done" })
			b.waitFor(id, "the end of the background work is told", runsBehind(0))
			until.True(t, "the process ends", func() bool { return b.executor.find(id) == nil })
			events := b.hub.received(id)
			if slices.ContainsFunc(events, func(event nodelink.AgentEvent) bool { return strings.Contains(event.Detail, "ended, because") }) {
				t.Fatalf("finished work is told as lost: %+v", events)
			}
		})
	}
}

func TestBackgroundWorkThatEndsWithTheAgentIsTold(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		work   time.Duration
		end    func(b *bench)
		reason string
	}{
		"after a day":          {200 * time.Millisecond, func(*bench) {}, longIdleReason},
		"with its node":        {time.Hour, func(b *bench) { b.executor.Close() }, shutdownReason},
		"when agents are off ": {time.Hour, func(b *bench) { b.executor.shutDown(b.executor.running(), turnedOffReason) }, turnedOffReason},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, func(executor *Executor) { executor.timing.idle, executor.timing.work = 50*time.Millisecond, test.work })
			id := b.start(b.request(claudeName, b.computer.Folder("app"), "background"))
			b.waitFor(id, "the background work is told", runsBehind(1))
			b.waitForState(id, stateIdle)
			test.end(b)
			events := b.hub.received(id)
			until.True(t, "the lost work is told", func() bool {
				events = b.hub.received(id)
				return slices.ContainsFunc(events, runsBehind(0))
			})
			last := events[slices.IndexFunc(events, runsBehind(0))]
			if last.Detail != "1 background task ended, because "+test.reason || last.State != "" {
				t.Fatalf("the lost work is told as %+v", last)
			}
		})
	}
}

func TestBackgroundTasksOfClaudeAreCounted(t *testing.T) {
	t.Parallel()
	report, talk, _ := converseWithClaude(t)
	for _, line := range []string{
		`{"type":"system","subtype":"task_started","task_id":"a","is_backgrounded":true}`,
		`{"type":"system","subtype":"task_started","task_id":"b","is_backgrounded":false}`,
		`{"type":"system","subtype":"task_started","task_id":"c","ambient":true}`,
		`{"type":"system","subtype":"task_started","task_id":"d"}`,
		`{"type":"system","subtype":"task_notification","task_id":"a"}`,
		`{"type":"system","subtype":"background_tasks_changed","tasks":[{"task_id":"e"},{"task_id":"f"},{"task_id":"g","ambient":true}]}`,
		`{"type":"system","subtype":"task_notification","task_id":"e"}`,
		`{"type":"system","subtype":"background_tasks_changed","tasks":[]}`,
	} {
		talk.receive([]byte(line))
	}
	wantNoted(t, report, "behind 1", "behind 2", "behind 1", "behind 2", "behind 0")
}
