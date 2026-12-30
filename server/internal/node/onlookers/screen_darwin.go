package onlookers

import (
	"context"
	"fmt"
	"log/slog"
	"os/exec"

	"golang.org/x/sys/unix"

	"github.com/xicko/tsynapse/server/internal/printed"
)

const (
	logProgram     = "/usr/bin/log"
	netstatProgram = "/usr/sbin/netstat"
	viewersOnly    = `processImagePath == "/System/Library/CoreServices/RemoteManagement/screensharingd.bundle/Contents/MacOS/screensharingd" AND eventMessage BEGINSWITH "Authentication: SUCCEEDED "`
	aTurnOfTheLog  = "1h"
)

func thisScreen(logger *slog.Logger) source {
	return newMac(startOf, listOnMac, followOwnLog, logger)
}

func listPrograms(context.Context) ([]program, error) {
	running, err := unix.SysctlKinfoProcSlice("kern.proc.all")
	if err != nil {
		return nil, fmt.Errorf("list the programs: %w", err)
	}
	listed := make([]program, len(running))
	for at := range running {
		listed[at] = program{id: running[at].Proc.P_pid, name: unix.ByteSliceToString(running[at].Proc.P_comm[:])}
	}
	return listed, nil
}

func listOnMac(ctx context.Context) ([]connection, error) {
	listed, err := printed.Answer(exec.CommandContext(ctx, netstatProgram, "-anbW", "-p", "tcp"))
	if err != nil {
		return nil, fmt.Errorf("list the connections: %w", err)
	}
	return connectionsOfMac(string(listed)), nil
}

func followOwnLog(ctx context.Context, each func(line []byte)) error {
	command := exec.CommandContext(ctx, logProgram, "stream", "--style", "ndjson", "--timeout", aTurnOfTheLog, "--predicate", viewersOnly)
	return printed.EachLine(ctx, command, each)
}
