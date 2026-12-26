//go:build darwin || linux

package terminals

import (
	"crypto/sha256"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"syscall"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/node/executabletest"
	"github.com/xicko/tsynapse/server/internal/node/terminal"
)

func newShellRig(t *testing.T, script string) *rig {
	t.Helper()
	path := filepath.Join(t.TempDir(), "shell")
	if err := executabletest.WriteFile(path, []byte("#!/bin/sh\n"+script), 0o700); err != nil {
		t.Fatal(err)
	}
	built := &rig{t: t}
	executor := terminal.New(config.Node{Shell: path}, slog.New(slog.DiscardHandler))
	built.build(executor.Handlers(nil))
	return built
}

func (r *rig) openShell() string {
	r.t.Helper()
	answer := r.request(me, http.MethodPost, "/terminals", map[string]any{"nodeId": nodeID}, http.StatusCreated)
	return coretest.Decode[Terminal](r.t, answer).ID
}

func (c *client) process(label string) int {
	c.t.Helper()
	pattern := regexp.MustCompile(label + `=(\d+)\s`)
	for !pattern.MatchString(c.shown.String()) {
		c.waitForBytes(c.shown.Len() + 1)
	}
	process, err := strconv.Atoi(pattern.FindStringSubmatch(c.shown.String())[1])
	if err != nil {
		c.t.Fatal(err)
	}
	return process
}

func isRunning(process int) bool {
	return syscall.Kill(process, 0) == nil
}

func TestARealShell(t *testing.T) {
	t.Parallel()
	rig := newShellRig(t, `exec /bin/sh`)
	id := rig.openShell()
	client := rig.join(id)
	client.send(websocket.MessageBinary, "echo answer-$((40 + 2))\n")
	client.waitFor("answer-42")
	client.send(websocket.MessageText, `{"columns":132,"rows":43}`)
	client.send(websocket.MessageBinary, "stty size\n")
	client.waitFor("43 132")
	client.send(websocket.MessageBinary, "sleep 600 & echo job=$!\n")
	job := client.process("job")
	client.drop()

	client = rig.join(id)
	client.waitFor("answer-42")
	client.send(websocket.MessageBinary, "echo back-$((1 + 1))\n")
	client.waitFor("back-2")
	if !isRunning(job) {
		t.Fatal("the job ended with the socket")
	}
	client.send(websocket.MessageBinary, "exit 7\n")
	client.wantExit(7)
	until.True(t, "the job is gone", func() bool { return !isRunning(job) })
	rig.wantAudit(audited(openAction, core.Succeeded), audited(closeAction, core.Succeeded))
}

func TestClosingARealShellLeavesNoProcess(t *testing.T) {
	t.Parallel()
	rig := newShellRig(t, `
echo shell=$$
nohup sleep 600 >/dev/null 2>&1 &
echo child=$!
wait
`)
	id := rig.openShell()
	client := rig.join(id)
	shell, child := client.process("shell"), client.process("child")
	if !isRunning(shell) || !isRunning(child) {
		t.Fatal("the processes did not start")
	}
	rig.request(me, http.MethodDelete, "/terminals/"+id, nil, http.StatusNoContent)
	client.wantClosed(statusGone)
	until.True(t, "both processes are gone", func() bool { return !isRunning(shell) && !isRunning(child) })
}

func TestAShellThatReadsNothingCanBeLeftAndClosed(t *testing.T) {
	t.Parallel()
	rig := newShellRig(t, "stty raw -echo\necho shell=$$\nexec sleep 600\n")
	rig.run(time.Minute, 50*time.Millisecond, 5*time.Second)
	id := rig.openShell()
	client := rig.join(id)
	shell := client.process("shell")
	client.paste(numbered(messageLimit)(0), 4)
	time.Sleep(200 * time.Millisecond)
	client.drop()
	until.True(t, "the socket's handler ended", func() bool { return rig.sockets.Load() == 0 })
	if !isRunning(shell) {
		t.Fatal("the shell ended with the socket")
	}
	rig.request(me, http.MethodDelete, "/terminals/"+id, nil, http.StatusNoContent)
	until.True(t, "the shell is gone", func() bool { return !isRunning(shell) })
}

func TestFiftyMegabytesThroughASlowReader(t *testing.T) {
	t.Parallel()
	const width, lines = 100, 500_000
	finished := filepath.Join(t.TempDir(), "finished")
	rig := newShellRig(t, fmt.Sprintf(`
stty -opost -echo
echo ready
read line
awk 'BEGIN { for (line = 0; line < %d; line++) printf "%%0%dd\n", line }'
touch %s
exit 5
`, lines, width-1, finished))
	client := rig.join(rig.openShell())
	client.waitFor("ready\n")
	client.shown.Reset()
	client.send(websocket.MessageBinary, "\n")
	time.Sleep(2 * time.Second)
	if _, err := os.Stat(finished); err == nil {
		t.Fatal("the shell printed everything before anybody read it")
	}

	got, want := sha256.New(), sha256.New()
	received, frames := 0, 0
	for received < width*lines {
		kind, message, err := client.read()
		if err != nil || kind != websocket.MessageBinary {
			t.Fatalf("after %d bytes: %v %q, %v", received, kind, message, err)
		}
		got.Write(message)
		received += len(message)
		if frames++; frames%16 == 0 {
			<-time.After(time.Millisecond)
		}
	}
	client.wantExit(5)
	for line := range lines {
		fmt.Fprintf(want, "%0*d\n", width-1, line)
	}
	if received != width*lines || client.shown.Len() != 0 {
		t.Fatalf("received %d bytes, want %d", received+client.shown.Len(), width*lines)
	}
	if string(got.Sum(nil)) != string(want.Sum(nil)) {
		t.Fatal("the output was changed or reordered")
	}
}

func TestARealShellStartsACommandOnlyWithEnter(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	started := filepath.Join(folder, "started")
	rig := newShellRig(t, `cd '`+folder+`' && PS1='ready> ' exec /bin/sh -i`)
	opened := rig.request(me, http.MethodPost, "/terminals", map[string]any{"nodeId": nodeID, "typed": "touch started"}, http.StatusCreated)
	client := rig.join(coretest.Decode[Terminal](t, opened).ID)
	client.waitFor("touch started")
	time.Sleep(200 * time.Millisecond)
	if _, err := os.Stat(started); err == nil {
		t.Fatal("the command started by itself")
	}
	client.send(websocket.MessageBinary, "\r")
	until.True(t, "the command ran", func() bool {
		_, err := os.Stat(started)
		return err == nil
	})
}
