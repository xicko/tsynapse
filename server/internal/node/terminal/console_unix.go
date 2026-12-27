//go:build darwin || linux

package terminal

import (
	"cmp"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/creack/pty"
	"golang.org/x/sys/unix"

	"github.com/xicko/tsynapse/server/internal/clock"
)

const (
	hangupPatience = 2 * time.Second
	killPatience   = 5 * time.Second
	checkInterval  = 10 * time.Millisecond
	quietAfterExit = 500 * time.Millisecond
	leftAfterExit  = 1 << 20
	signalBase     = 128
	unknownExit    = -1
	unknownProgram = "a program"
)

type directConsole struct {
	command   *exec.Cmd
	terminal  *os.File
	ended     atomic.Bool
	remaining int
}

func supported() error {
	return nil
}

func startDirect(plan launch, initial size) (console, error) {
	keepIgnoredSignalsHere()
	command := &exec.Cmd{Path: plan.path, Args: plan.arguments, Dir: plan.directory, Env: plan.environment}
	master, err := pty.StartWithSize(command, &pty.Winsize{Cols: initial.columns, Rows: initial.rows})
	if err != nil {
		return nil, fmt.Errorf("start in a pseudo-terminal: %w", err)
	}
	defer func() { _ = master.Close() }()
	terminal, err := withoutBlocking(master)
	if err != nil {
		_ = command.Process.Kill()
		_ = command.Wait()
		return nil, err
	}
	return &directConsole{command: command, terminal: terminal, remaining: leftAfterExit}, nil
}

func keepIgnoredSignalsHere() {
	for _, ignored := range []os.Signal{unix.SIGHUP, unix.SIGINT} {
		if signal.Ignored(ignored) {
			signal.Notify(make(chan os.Signal, 1), ignored)
		}
	}
}

func withoutBlocking(master *os.File) (*os.File, error) {
	descriptor, err := unix.FcntlInt(master.Fd(), unix.F_DUPFD_CLOEXEC, 0)
	if err != nil {
		return nil, fmt.Errorf("copy the pseudo-terminal: %w", err)
	}
	if err := unix.SetNonblock(descriptor, true); err != nil {
		_ = unix.Close(descriptor)
		return nil, fmt.Errorf("prepare the pseudo-terminal: %w", err)
	}
	return os.NewFile(uintptr(descriptor), master.Name()), nil
}

func (c *directConsole) read(buffer []byte) (int, error) {
	ended := c.ended.Load()
	if ended {
		if c.remaining <= 0 {
			return 0, io.EOF
		}
		_ = c.terminal.SetReadDeadline(time.Now().Add(quietAfterExit))
	}
	count, err := c.terminal.Read(buffer)
	if ended {
		c.remaining -= count
	}
	return count, err
}

func (c *directConsole) write(input []byte) {
	_, _ = c.terminal.Write(input)
}

func (c *directConsole) resize(to size) {
	connection, err := c.terminal.SyscallConn()
	if err != nil {
		return
	}
	_ = connection.Control(func(descriptor uintptr) {
		_ = unix.IoctlSetWinsize(int(descriptor), unix.TIOCSWINSZ, &unix.Winsize{Col: to.columns, Row: to.rows})
	})
}

func (c *directConsole) wait() int {
	_ = c.command.Wait()
	state := c.command.ProcessState
	if state == nil {
		return unknownExit
	}
	if status, known := state.Sys().(syscall.WaitStatus); known && status.Signaled() {
		return signalBase + int(status.Signal())
	}
	return state.ExitCode()
}

func (c *directConsole) end() bool {
	ended := hangUp(c.leader())
	c.ended.Store(true)
	_ = c.terminal.SetReadDeadline(time.Now().Add(quietAfterExit))
	return ended
}

func (c *directConsole) running() string {
	group := 0
	connection, err := c.terminal.SyscallConn()
	if err != nil {
		return ""
	}
	_ = connection.Control(func(descriptor uintptr) {
		group, _ = unix.IoctlGetInt(int(descriptor), unix.TIOCGPGRP)
	})
	return programOf(c.leader(), group)
}

func programOf(shell, group int) string {
	if group <= 0 || group == shell {
		return ""
	}
	return cmp.Or(programName(group), unknownProgram)
}

func (c *directConsole) leader() int {
	return c.command.Process.Pid
}

func (c *directConsole) holds(process int) bool {
	return belongsTo(c.leader(), process)
}

func (c *directConsole) hasOthers() bool {
	return hasSeveral(c.leader())
}

func hasSeveral(leader int) bool {
	members, err := sessionMembers(leader)
	return err == nil && len(members) > 1
}

func (c *directConsole) close() {
	_ = c.terminal.Close()
}

func hangUp(leader int) bool {
	signalSession(leader, unix.SIGHUP)
	signalSession(leader, unix.SIGCONT)
	return sessionEnds(leader, hangupPatience) || killSession(leader)
}

func killSession(leader int) bool {
	for deadline := time.Now().Add(killPatience); clock.AwakeUntil(deadline) > 0; {
		signalSession(leader, unix.SIGKILL)
		if sessionEnds(leader, checkInterval) {
			return true
		}
	}
	return false
}

func sessionEnds(leader int, patience time.Duration) bool {
	for deadline := time.Now().Add(patience); ; time.Sleep(checkInterval) {
		members, err := sessionMembers(leader)
		if err == nil && len(members) == 0 {
			return true
		}
		if clock.AwakeUntil(deadline) < 0 {
			return false
		}
	}
}

func signalSession(leader int, signal unix.Signal) {
	members, _ := sessionMembers(leader)
	for _, process := range members {
		_ = unix.Kill(process, signal)
	}
}

func belongsTo(leader, process int) bool {
	session, err := unix.Getsid(process)
	return err == nil && session == leader
}
