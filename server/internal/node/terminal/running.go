package terminal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/node/processes"
	"github.com/xicko/tsynapse/server/internal/node/tools"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/printed"
)

const (
	usualCommand  = 2 * time.Minute
	endPatience   = 2 * time.Second
	outputGrace   = time.Second
	commandMarker = "command-"
)

func (e *Executor) run(ctx context.Context, body json.RawMessage, stream *nodelink.Stream) (any, error) {
	var request nodelink.TerminalRun
	if err := json.Unmarshal(body, &request); err != nil || len(request.Command) == 0 || request.Command[0] == "" || request.Seconds < 0 || holdsNul(request) {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the command is not valid")
	}
	plan, err := e.prepareCommand(ctx, request)
	if err != nil {
		return nil, err
	}
	if request.OnlyTry {
		return nodelink.TerminalRan{Folder: plan.directory}, nil
	}
	closed := e.usage.open(true)
	defer closed()
	limit, longest := usualCommand, nodelink.LongestCommand
	output := &lastOutput{}
	if request.Watched {
		longest = nodelink.LongestWatchedCommand
		defer output.follow(ctx, stream)()
	}
	if request.Seconds > 0 {
		limit = min(time.Duration(request.Seconds)*time.Second, longest)
	}
	return runToEnd(ctx, plan, limit, output)
}

func holdsNul(request nodelink.TerminalRun) bool {
	return strings.ContainsRune(request.Folder, 0) || slices.ContainsFunc(request.Command, func(argument string) bool { return strings.ContainsRune(argument, 0) })
}

func (e *Executor) prepareCommand(ctx context.Context, request nodelink.TerminalRun) (launch, error) {
	account, err := user.Current()
	if err != nil {
		return launch{}, fmt.Errorf("find the account of this node: %w", err)
	}
	directory, noFolder := findDirectory(account.HomeDir, request.Folder)
	name := request.Command[0]
	if filepath.Base(name) != name && !filepath.IsAbs(name) {
		if noFolder != nil {
			return launch{}, noFolder
		}
		name = filepath.Join(directory, name)
	}
	program, err := tools.FindTyped(ctx, name)
	if err != nil {
		return launch{}, nodelink.Errorf(nodelink.CodeNotFound, "the program does not exist on this computer")
	}
	if noFolder != nil {
		return launch{}, noFolder
	}
	shell, err := findShell(ctx, e.settings.Shell)
	if err != nil {
		return launch{}, nodelink.Errorf(nodelink.CodeUnavailable, "this computer has no usable shell")
	}
	folders := slices.Concat(filepath.SplitList(os.Getenv("PATH")), tools.Folders())
	return launch{
		path:        program,
		arguments:   request.Command,
		directory:   directory,
		environment: append(environment(os.Environ(), account, shell, directory), "TERM=dumb", "PATH="+strings.Join(folders, string(filepath.ListSeparator))),
	}, nil
}

func prepare(ctx context.Context, program string, arguments []string) *exec.Cmd {
	command := exec.CommandContext(ctx, program)
	command.Args = arguments
	command.WaitDelay = outputGrace
	return command
}

func runToEnd(ctx context.Context, plan launch, limit time.Duration, output *lastOutput) (nodelink.TerminalRan, error) {
	limited, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	mark := commandMarker + uuid.NewString()
	command := prepare(context.WithoutCancel(ctx), plan.path, plan.arguments)
	command.Dir = plan.directory
	command.Env = slices.Concat(plan.environment, []string{processes.Mark(mark)})
	command.Stdout, command.Stderr = output, output
	processes.Prepare(command)
	began := time.Now()
	if err := command.Start(); err != nil {
		return nodelink.TerminalRan{}, nodelink.Errorf(nodelink.CodeUnavailable, "the command could not be started")
	}
	tree, err := processes.Follow(command, mark, func(map[int]int64) {})
	if err != nil {
		return nodelink.TerminalRan{}, errors.Join(fmt.Errorf("follow a command: %w", err), command.Process.Kill(), command.Wait())
	}
	defer tree.Close()
	exited, killed := make(chan struct{}), make(chan struct{})
	mayRest := context.AfterFunc(limited, func() {
		defer close(killed)
		tree.Terminate()
		select {
		case <-exited:
		case <-time.After(endPatience):
		}
		tree.Kill()
	})
	err = printed.Ended(command.Wait())
	close(exited)
	if !mayRest() {
		<-killed
	}
	var ended *exec.ExitError
	switch {
	case ctx.Err() != nil:
		return nodelink.TerminalRan{}, ctx.Err()
	case err != nil && !errors.As(err, &ended):
		return nodelink.TerminalRan{}, fmt.Errorf("run a command: %w", err)
	}
	ran := nodelink.TerminalRan{Folder: plan.directory, ExitCode: command.ProcessState.ExitCode(), TimedOut: limited.Err() != nil, Milliseconds: clock.AwakeSince(began).Milliseconds()}
	ran.Output, ran.LeftOut = output.text()
	return ran, nil
}
