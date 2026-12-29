package logins

import (
	"context"
	"errors"
	"os/exec"
)

const (
	openTerminals = "/var/run/utmpx"
	logProgram    = "/usr/bin/log"
	viewersOnly   = `processImagePath == "/System/Library/CoreServices/RemoteManagement/screensharingd.bundle/Contents/MacOS/screensharingd" AND eventMessage BEGINSWITH "Authentication: SUCCEEDED "`
)

var errLogEnded = errors.New("the system log ended")

func thisComputer() ([]sessions, reader) {
	return []sessions{&terminals{file: openTerminals}, &sharedScreen{follow: followLog}}, nil
}

func followLog(ctx context.Context, each func(line []byte)) error {
	command := exec.CommandContext(ctx, logProgram, "stream", "--style", "ndjson", "--predicate", viewersOnly)
	if err := eachLine(ctx, command, each); err != nil {
		return err
	}
	return errLogEnded
}
