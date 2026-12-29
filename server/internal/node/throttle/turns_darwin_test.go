package throttle

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/processes"
	"github.com/xicko/tsynapse/server/internal/until"
)

func TestAProgramThatBecomesRootWhileItIsStoppedGoesOn(t *testing.T) {
	t.Parallel()
	const program = "/usr/bin/top"
	if details, err := os.Stat(program); err != nil || details.Mode()&os.ModeSetuid == 0 {
		t.Skip(program + " does not become root on this computer")
	}
	written := filepath.Join(t.TempDir(), "process")
	agent := work(t, InTurns(quiet()), "shop", "one", "echo $$ > '"+written+"'; exec "+program+" -l 0 >/dev/null")
	var stopped processes.Process
	until.True(t, "the program is root", func() bool {
		content, _ := os.ReadFile(written)
		id, _ := strconv.Atoi(strings.TrimSpace(string(content)))
		stopped = processes.ProcessOf(id)
		return stopped.Runs() && len(agent.tree.Members(look(t))) == 0
	})
	if err := syscall.Kill(stopped.ID, syscall.SIGSTOP); err != nil {
		t.Fatal(err)
	}
	until.Equal(t, "the program stands still", true, stopped.IsPaused)
	seat := agent.place.seat.(*turnSeat)
	seat.turns.mutex.Lock()
	seat.stopped[processes.Member(stopped)] = struct{}{}
	seat.resume()
	seat.turns.mutex.Unlock()
	until.True(t, "the program goes on", func() bool { return !stopped.IsPaused() })
}

func look(t *testing.T) processes.Snapshot {
	t.Helper()
	seen, err := processes.Look()
	if err != nil {
		t.Fatal(err)
	}
	return seen
}
