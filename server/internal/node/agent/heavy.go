package agent

import (
	"runtime"
	"strings"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/installed"
	"github.com/xicko/tsynapse/server/internal/node/heavy"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (e *Executor) offerQueue(stateFolder string) {
	program, err := installed.Itself()
	if err != nil || strings.ContainsAny(program, "\"\n") {
		e.logger.Warn("agents are not told about the queue for heavy work", "error", err)
		return
	}
	e.queue, e.queueProgram = heavy.In(stateFolder, 1), program
}

func (r run) aboutHeavyWork() string {
	if r.queueProgram == "" {
		return ""
	}
	command := `"` + r.queueProgram + `" heavy -- `
	if runtime.GOOS == "windows" {
		command = `& ` + command + "(without the & in Bash) "
	}
	return "Heavy work takes turns on this computer, for all agents together. " +
		"When a command keeps many processors busy for more than about a minute, such as a full build, a whole test suite or a container image, run it as: " +
		command + "<your command>. It waits for its turn, then runs your command and gives back its output and exit code. " +
		"Because it may wait long, start it in the background or with a long time limit. " +
		"For a measurement, write --alone before the --, so nothing heavy runs beside it. " +
		"Do not use it for short commands, servers or watchers."
}

func (e *Executor) heavyWork() []nodelink.AgentHeavyWork {
	if e.queue == nil {
		return nil
	}
	works, err := e.queue.List()
	if err != nil {
		e.logger.Warn("the queue for heavy work cannot be read", "error", withoutPath(err))
	}
	var told []nodelink.AgentHeavyWork
	for _, work := range works {
		since := work.Queued
		if work.Runs() {
			since = work.Began
		}
		if since.IsZero() {
			continue
		}
		about := nodelink.AgentHeavyWork{Command: heavy.Shown([]string{work.Command}), Runs: work.Runs(), ForMillis: clock.Since(since).Milliseconds()}
		if uuid.Validate(work.SessionID) == nil {
			about.SessionID = work.SessionID
		}
		told = append(told, about)
	}
	return told
}
