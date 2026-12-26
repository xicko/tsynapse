//go:build darwin || linux

package terminals

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/node/terminal"
	"github.com/xicko/tsynapse/server/internal/node/tmux"
	"github.com/xicko/tsynapse/server/internal/node/tmux/tmuxtest"
)

func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == tmux.LauncherCommand {
		fmt.Fprintln(os.Stderr, tmux.BecomeShell(os.Args[2:]))
		os.Exit(1)
	}
	os.Exit(m.Run())
}

func (c *computer) restartNode() {
	c.t.Helper()
	c.unlink()
	c.executor.Close()
	c.executor = terminal.New(c.settings, slog.New(slog.DiscardHandler))
	if err := c.executor.Available(c.t.Context()); err != nil {
		c.t.Fatal(err)
	}
}

func (c *client) showUntil(text string) {
	c.t.Helper()
	for !strings.Contains(c.shown.String(), text) {
		kind, message, err := c.read()
		if err != nil {
			c.t.Fatalf("%q never came: %q, %v", text, c.shown.String(), err)
		}
		if kind == websocket.MessageBinary {
			c.shown.Write(message)
		}
	}
}

func TestATerminalInTmuxOutlivesItsNode(t *testing.T) {
	t.Parallel()
	computer := newComputerWith(t, family+`while read line; do echo "got $line"; done`, tmuxtest.StateFolder(t))
	id := computer.openShell()
	client, _ := computer.joinWithWindow(id, largestWindow)
	shell, child := client.process("shell"), client.process("child")

	for _, word := range []string{"once", "twice"} {
		computer.restartNode()
		client.waitForNotice(`{"node":"away"}`)
		computer.link()
		told := client.waitForReplay()
		if told.Bytes == 0 || told.Skipped != 0 {
			t.Fatalf("the socket was told %+v", told)
		}
		client.send(websocket.MessageBinary, word+"\n")
		client.showUntil("got " + word)
		if again := client.process("shell"); again != shell || !isRunning(shell) || !isRunning(child) {
			t.Fatalf("shell %d is not the shell %d of before", again, shell)
		}
	}

	computer.request(me, http.MethodDelete, "/terminals/"+id, nil, http.StatusNoContent)
	until.True(t, "both processes are gone", func() bool { return !isRunning(shell) && !isRunning(child) })
	computer.wantNoRows()
	computer.wantAudit(audited(openAction, core.Succeeded), audited(closeAction, core.Succeeded))
}

func TestATerminalInTmuxClosedWithoutItsNodeEndsWithTheNextOne(t *testing.T) {
	t.Parallel()
	computer := newComputerWith(t, family+`read line`, tmuxtest.StateFolder(t))
	id := computer.openShell()
	client := computer.join(id)
	shell, child := client.process("shell"), client.process("child")
	computer.restartNode()
	computer.request(me, http.MethodDelete, "/terminals/"+id, nil, http.StatusNoContent)
	computer.wantNoRows()
	if !isRunning(shell) || !isRunning(child) {
		t.Fatal("a process ended before the hub was asked")
	}
	computer.link()
	until.True(t, "both processes are gone", func() bool { return !isRunning(shell) && !isRunning(child) })
}
