package onlookers

import (
	"context"
	"fmt"
	"log/slog"
	"os/exec"
	"time"

	"golang.org/x/sys/unix"

	"github.com/xicko/tsynapse/server/internal/printed"
)

const (
	logProgram     = "/usr/bin/log"
	netstatProgram = "/usr/sbin/netstat"
	sharingProgram = "screensharingd"
	viewersOnly    = `processImagePath == "/System/Library/CoreServices/RemoteManagement/screensharingd.bundle/Contents/MacOS/screensharingd" AND eventMessage BEGINSWITH "Authentication: SUCCEEDED "`
	aTurnOfTheLog  = "1h"
)

func thisScreen(logger *slog.Logger) source {
	return newMac(sharingSince, listOnMac, followOwnLog, logger)
}

func sharingSince() (time.Time, bool, error) {
	running, err := unix.SysctlKinfoProcSlice("kern.proc.all")
	if err != nil {
		return time.Time{}, false, fmt.Errorf("list the programs: %w", err)
	}
	for _, one := range running {
		if unix.ByteSliceToString(one.Proc.P_comm[:]) == sharingProgram {
			return time.Unix(0, one.Proc.P_starttime.Nano()), true, nil
		}
	}
	return time.Time{}, false, nil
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
