//go:build darwin || linux

package terminal

import (
	"context"
	"errors"
	"time"

	"golang.org/x/sys/unix"

	"github.com/xicko/tsynapse/server/internal/installed"
	"github.com/xicko/tsynapse/server/internal/node/tmux"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type keptConsole struct {
	shell *tmux.KeptShell
}

func keeperFor(stateFolder string) *tmux.Keeper {
	program, err := installed.Itself()
	if err != nil || stateFolder == "" {
		return nil
	}
	return tmux.NewKeeper(stateFolder, []string{program, tmux.LauncherCommand}, nodelink.TerminalLifeAlone)
}

func (e *Executor) startKept(ctx context.Context, hub string, request nodelink.TerminalOpen, plan launch) (console, error) {
	shell, err := e.keeper.Start(ctx, tmux.Shell{
		Name:        request.KeepAs,
		Hub:         hub,
		Path:        plan.path,
		Arguments:   plan.arguments,
		Directory:   plan.directory,
		Environment: plan.environment,
		Columns:     request.Columns,
		Rows:        request.Rows,
		Foreground:  request.Foreground,
		Background:  request.Background,
	})
	if err != nil {
		return nil, err
	}
	return keptConsole{shell: shell}, nil
}

func (c keptConsole) read(buffer []byte) (int, error) {
	return c.shell.Read(buffer)
}

func (c keptConsole) write(input []byte) {
	c.shell.Type(input)
}

func (c keptConsole) resize(to size) {
	c.shell.Resize(to.columns, to.rows)
}

func (c keptConsole) wait() int {
	return c.shell.Wait()
}

func (c keptConsole) end() bool {
	ended := endLeft(c.leader(), c.shell.HasExited())
	c.shell.Forget(context.Background())
	return ended
}

func endLeft(leader int, hasExited bool) bool {
	if leader <= 1 || hasExited && isRunning(leader) {
		return true
	}
	return hangUp(leader)
}

func isRunning(process int) bool {
	err := unix.Kill(process, 0)
	return err == nil || errors.Is(err, unix.EPERM)
}

func (c keptConsole) running() string {
	return programOf(c.leader(), tmux.ForegroundGroup(c.leader()))
}

func (c keptConsole) leader() int {
	return c.shell.Leader()
}

func (c keptConsole) holds(process int) bool {
	return belongsTo(c.leader(), process)
}

func (c keptConsole) hasOthers() bool {
	return hasSeveral(c.leader())
}

func (c keptConsole) close() {
	c.shell.Close()
}

func (c keptConsole) rememberLeft(left time.Time) {
	c.shell.RememberLeft(left)
}
