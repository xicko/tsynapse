//go:build darwin || linux

package terminals

import (
	"context"
	"encoding/json"
	"log/slog"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/node/adb"
	"github.com/xicko/tsynapse/server/internal/node/executabletest"
	"github.com/xicko/tsynapse/server/internal/node/terminal"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/scrollback"
)

const family = `
stty -echo -opost
echo shell=$$
nohup sleep 600 >/dev/null 2>&1 &
echo child=$!
`

type computer struct {
	*rig
	settings config.Node
	executor *terminal.Executor
	phones   *adb.Executor
}

func newComputer(t *testing.T, script string) *computer {
	t.Helper()
	return newComputerWith(t, script, "")
}

func newComputerWith(t *testing.T, script, stateFolder string) *computer {
	t.Helper()
	path := filepath.Join(t.TempDir(), "shell")
	if err := executabletest.WriteFile(path, []byte("#!/bin/sh\n"+script), 0o700); err != nil {
		t.Fatal(err)
	}
	settings := config.Node{Shell: path, StateDir: stateFolder}
	built := &computer{rig: &rig{t: t}, settings: settings, executor: terminal.New(settings, slog.New(slog.DiscardHandler))}
	t.Cleanup(func() { built.executor.Close() })
	built.fixture = coretest.New(databasetest.New(t))
	built.fixture.Dependencies.Config.Environment = config.Development
	built.startHub()
	built.run(time.Minute, time.Minute, time.Minute)
	built.link()
	return built
}

func (c *computer) link() {
	c.t.Helper()
	handlers := c.executor.Handlers(nil)
	if c.phones != nil {
		maps.Copy(handlers, c.phones.Handlers(nil))
	}
	c.linkNode(handlers)
	linked := c.node.peer
	ctx, cancel := context.WithCancel(context.Background())
	var running sync.WaitGroup
	running.Go(func() { _ = c.executor.Run(ctx, linked) })
	if c.phones != nil {
		running.Go(func() { _ = c.phones.Run(ctx, linked) })
	}
	c.t.Cleanup(func() {
		cancel()
		running.Wait()
	})
}

func (c *computer) unlink() {
	c.t.Helper()
	_ = c.node.CloseNow()
	until.True(c.t, "the node is away", func() bool { return len(c.registry.NodeIDs()) == 0 })
}

func (c *computer) restartHub(between func()) {
	c.t.Helper()
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		c.service.leave()
	}()
	between()
	until.Received(c.t, stopped)
	c.unlink()
	c.startHub()
	c.run(time.Minute, time.Minute, time.Minute)
}

func (c *computer) only() Terminal {
	c.t.Helper()
	items := coretest.Decode[TerminalList](c.t, c.request(me, http.MethodGet, "/terminals", nil, http.StatusOK)).Items
	if len(items) != 1 {
		c.t.Fatalf("%d terminals are listed, want one", len(items))
	}
	return items[0]
}

func (c *computer) wantNoRows() {
	c.t.Helper()
	until.True(c.t, "the ended terminals are forgotten", func() bool {
		rows, err := c.service.queries.ListTerminals(c.t.Context())
		return err == nil && len(rows) == 0
	})
}

func (c *client) waitForNotice(want string) {
	c.t.Helper()
	for {
		kind, message, err := c.read()
		if err != nil {
			c.t.Fatalf("the socket ended with %v before %s", err, want)
		}
		if kind == websocket.MessageBinary {
			c.shown.Write(message)
			continue
		}
		if string(message) == want {
			return
		}
		if strings.Contains(string(message), "replay") {
			c.t.Fatalf("the hub sent %s, want %s", message, want)
		}
	}
}

func (c *client) waitForReplay() replay {
	c.t.Helper()
	for {
		kind, message, err := c.read()
		if err != nil {
			c.t.Fatalf("the socket ended with %v before the replay", err)
		}
		var notice struct {
			Replay *replay `json:"replay"`
		}
		if kind == websocket.MessageText && json.Unmarshal(message, &notice) == nil && notice.Replay != nil {
			c.shown.Reset()
			return *notice.Replay
		}
	}
}

func TestATerminalWaitsForItsComputer(t *testing.T) {
	t.Parallel()
	computer := newComputer(t, family+`while read line; do echo "got $line"; done`)
	id := computer.openShell()
	client, _ := computer.joinWithWindow(id, largestWindow)
	shell := client.process("shell")
	client.process("child")

	computer.unlink()
	client.waitForNotice(`{"node":"away"}`)
	if listed := computer.only(); !listed.Away || listed.ID != id {
		t.Fatalf("the list says %+v of a terminal on a computer that is away", listed)
	}
	client.send(websocket.MessageBinary, "lost\n")
	client.send(websocket.MessageText, `{"columns":90,"rows":30}`)
	until.True(t, "the size arrived", func() bool {
		found, err := computer.service.find(t.Context(), me, id)
		if err != nil {
			return false
		}
		found.mutex.Lock()
		defer found.mutex.Unlock()
		return found.resized != nil
	})
	if !isRunning(shell) {
		t.Fatal("the shell ended with the link")
	}

	computer.link()
	client.waitForNotice(`{"node":"linked"}`)
	client.send(websocket.MessageBinary, "back\n")
	client.waitFor("got back")
	if strings.Contains(client.shown.String(), "lost") {
		t.Fatal("what was typed while the computer was away was sent later")
	}
	if computer.only().Away {
		t.Fatal("the list says that a linked computer is away")
	}
	computer.wantAudit(audited(openAction, core.Succeeded))
}

func TestATerminalOutlivesTheHub(t *testing.T) {
	t.Parallel()
	computer := newComputer(t, family+`echo before; read line; echo "got $line"; read line; exit 6`)
	computer.key = "request-1"
	id := computer.openShell()
	client := computer.join(id)
	client.waitFor("before")
	shell, child := client.process("shell"), client.process("child")
	computer.restartHub(func() {
		client.wantClosed(websocket.StatusServiceRestart)
		if !isRunning(shell) || !isRunning(child) {
			t.Fatal("a process ended with the hub")
		}
	})
	if listed := computer.only(); !listed.Away || listed.ID != id || listed.NodeID != nodeID {
		t.Fatalf("after the restart the list says %+v", listed)
	}
	if got := computer.list(stranger); len(got) != 0 {
		t.Fatalf("after the restart a stranger sees %v", got)
	}
	if again := computer.openAgain(me, map[string]any{"nodeId": nodeID}); again != id {
		t.Fatalf("after the restart the same key opened %s, not %s", again, id)
	}

	computer.link()
	until.True(t, "the terminal is back", func() bool { return !computer.only().Away })
	client, told := computer.joinWithWindow(id, largestWindow)
	if !told.Complete || told.Bytes == 0 {
		t.Fatalf("after the restart the socket was told %+v", told)
	}
	client.waitFor("before")
	client.send(websocket.MessageBinary, "on\n")
	client.waitFor("got on")
	client.send(websocket.MessageBinary, "\n")
	if notice, err := client.finish(); notice != `{"exitCode":6}` {
		t.Fatalf("the terminal ended with %q, %v", notice, err)
	}
	computer.wantNoRows()
	until.True(t, "both processes are gone", func() bool { return !isRunning(shell) && !isRunning(child) })
	computer.wantAudit(audited(openAction, core.Succeeded), audited(closeAction, core.Succeeded))
}

func TestAnEndThatNobodySawOutlivesTheHub(t *testing.T) {
	t.Parallel()
	computer := newComputer(t, `echo done; exit 9`)
	id := computer.openShell()
	computer.wantAudit(audited(openAction, core.Succeeded), audited(closeAction, core.Succeeded))
	computer.restartHub(func() {})
	computer.link()
	client := computer.join(id)
	client.wantExit(9)
	if !strings.Contains(client.shown.String(), "done") {
		t.Fatalf("the client received %q", client.shown.String())
	}
	computer.wantNoRows()
}

func TestOutputOfAComputerThatWasAway(t *testing.T) {
	t.Parallel()
	const lines, width = 12_000, 100
	finished := filepath.Join(t.TempDir(), "finished")
	computer := newComputer(t, `stty -echo -opost; echo ready; read line; printf '\033[?1049h'; sleep 1
awk 'BEGIN { for (line = 0; line < 12000; line++) printf "%099d\n", line }'
touch `+finished+`; read line`)
	id := computer.openShell()
	client, _ := computer.joinWithWindow(id, largestWindow)
	client.waitFor("ready")
	client.send(websocket.MessageBinary, "\n")
	client.waitFor("\x1b[?1049h")
	seen := client.shown.Len()
	computer.unlink()
	until.True(t, "the program ran to its end", func() bool {
		_, err := os.Stat(finished)
		return err == nil
	})

	computer.link()
	told := client.waitForReplay()
	total := seen + lines*width
	if want := (replay{Modes: "\x1b[?1049h", Skipped: int64(total - scrollback.Size - seen)}); told != want {
		t.Fatalf("the socket was told %+v, want %+v", told, want)
	}
	client.waitForNotice(`{"node":"linked"}`)
	if got := client.waitForBytes(scrollback.Size); !strings.HasSuffix(got, "11999\n") {
		t.Fatalf("the output ends with %q", got[len(got)-20:])
	}
}

func TestClosingATerminalOfAComputerThatIsAway(t *testing.T) {
	t.Parallel()
	computer := newComputer(t, family+`read line`)
	id := computer.openShell()
	client := computer.join(id)
	shell, child := client.process("shell"), client.process("child")
	computer.unlink()
	computer.request(me, http.MethodDelete, "/terminals/"+id, nil, http.StatusNoContent)
	client.wantClosed(statusGone)
	computer.wantNoRows()
	if !isRunning(shell) {
		t.Fatal("the shell ended without a link")
	}
	computer.link()
	until.True(t, "both processes are gone", func() bool { return !isRunning(shell) && !isRunning(child) })
}

func TestTerminalsEndWithTheRightToUseThem(t *testing.T) {
	t.Parallel()
	for name, isAway := range map[string]bool{"while linked": false, "while away": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			computer := newComputer(t, family+`read line`)
			client := computer.join(computer.openShell())
			shell, child := client.process("shell"), client.process("child")
			if isAway {
				computer.unlink()
			}
			computer.service.NodeChanged(t.Context(), "node-2", nil)
			computer.service.NodeChanged(t.Context(), nodeID, []nodelink.Capability{nodelink.CapabilityTerminal})
			computer.only()
			computer.service.NodeChanged(t.Context(), nodeID, []nodelink.Capability{nodelink.CapabilityFiles})
			client.wantClosed(statusGone)
			computer.wantNoRows()
			if isAway {
				computer.link()
			}
			until.True(t, "both processes are gone", func() bool { return !isRunning(shell) && !isRunning(child) })
		})
	}
}

func TestATerminalOfALoginThatIsNoLongerAllowedEnds(t *testing.T) {
	t.Parallel()
	computer := newComputer(t, family+`read line`)
	computer.fixture.Dependencies.Config.Environment = config.Production
	computer.fixture.Dependencies.Config.AllowedLogins = []string{stranger, strings.ToUpper(me)}
	client := computer.join(computer.openShell())
	shell := client.process("shell")
	computer.restartHub(func() {})
	computer.only()
	computer.restartHub(func() { computer.fixture.Dependencies.Config.AllowedLogins = []string{stranger} })
	if got := computer.list(me); len(got) != 0 {
		t.Fatalf("%v is still listed", got)
	}
	computer.wantNoRows()
	computer.link()
	until.True(t, "the shell is gone", func() bool { return !isRunning(shell) })
}

func TestAnotherComputerCannotClaimATerminal(t *testing.T) {
	t.Parallel()
	computer := newComputer(t, `read line`)
	id := computer.openShell()
	var answer nodelink.TerminalSyncResult
	claim := nodelink.TerminalSync{Terminals: []string{id, "nonsense"}}
	if err := computer.linkAs("node-2", nil).peer.Call(t.Context(), nodelink.MethodTerminalSync, claim, &answer); err != nil {
		t.Fatal(err)
	}
	if len(answer.Close) != 2 {
		t.Fatalf("another computer was told to close %v, want both", answer.Close)
	}
	if listed := computer.only(); listed.NodeID != nodeID || listed.Away {
		t.Fatalf("the list says %+v", listed)
	}
}

func TestTheListNamesTheProgram(t *testing.T) {
	t.Parallel()
	computer := newComputer(t, `set -m; sleep 600; read line`)
	client := computer.join(computer.openShell())
	until.True(t, "the program is named", func() bool { return computer.only().Running == "sleep" })
	client.send(websocket.MessageBinary, "\x03")
	until.True(t, "the prompt has no name", func() bool { return computer.only().Running == "" })
}

func TestNothingIsClosedWhileTheHubCannotReadItsTerminals(t *testing.T) {
	t.Parallel()
	computer := newComputer(t, `read line`)
	id := computer.openShell()
	computer.restartHub(func() {
		if _, err := computer.fixture.Dependencies.Database.Exec(t.Context(), "ALTER TABLE terminals RENAME TO unreadable"); err != nil {
			t.Fatal(err)
		}
	})
	report := nodelink.TerminalSync{Terminals: []string{id}}
	if err := computer.linkAs(nodeID, nil).peer.Call(t.Context(), nodelink.MethodTerminalSync, report, nil); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
		t.Fatalf("the hub answered %v, want unavailable", err)
	}
	computer.request(me, http.MethodGet, "/terminals", nil, http.StatusInternalServerError)
	if _, err := computer.fixture.Dependencies.Database.Exec(t.Context(), "ALTER TABLE unreadable RENAME TO terminals"); err != nil {
		t.Fatal(err)
	}
	if got := computer.only(); got.ID != id {
		t.Fatalf("the list says %+v", got)
	}
}
