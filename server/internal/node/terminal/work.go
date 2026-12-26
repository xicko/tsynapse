package terminal

import (
	"fmt"
	"os"

	"github.com/xicko/tsynapse/server/internal/node"
)

const endsWithNode = "TSYN_TERMINAL_ENDS_WITH_NODE"

func EndsWithNode() bool { return os.Getenv(endsWithNode) != "" }

func (e *Executor) Work(by node.Asker) []node.Work {
	count := e.usage.endWithNode()
	var work []node.Work
	if by.InTerminal && count > 0 && e.kind.counts != nil {
		work = append(work, node.Work{What: "the terminal in which you typed this", Own: true})
		count--
	}
	if count > 0 {
		what := e.kind.held
		if e.kind.counts != nil {
			what = e.kind.counts(count)
		}
		work = append(work, node.Work{What: what})
	}
	if sends := e.sends(); sends != "" {
		work = append(work, node.Work{What: sends})
	}
	return work
}

func shellsAndCommands(count int) string {
	if count == 1 {
		return "a terminal or a command that somebody started from another device"
	}
	return fmt.Sprintf("%d terminals or commands that somebody started from another device", count)
}
