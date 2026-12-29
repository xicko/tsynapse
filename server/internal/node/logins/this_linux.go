package logins

import (
	"bufio"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"

	"github.com/xicko/tsynapse/server/internal/printed"
)

const (
	longestEntry = 1 << 20
	mostPatience = time.Second
)

func thisComputer() (sessions, reader) {
	return &logind{dial: func(ctx context.Context) (*dbus.Conn, error) { return dbus.ConnectSystemBus(dbus.WithContext(ctx)) }}, readJournal
}

func readJournal(ctx context.Context, arguments []string, each func(line []byte)) error {
	command := exec.CommandContext(ctx, "journalctl")
	command.Args = append(command.Args, arguments...)
	command.WaitDelay = mostPatience
	complaint := &printed.Ends{}
	command.Stderr = complaint
	output, err := command.StdoutPipe()
	if err != nil {
		return fmt.Errorf("open the output of journalctl: %w", err)
	}
	if err := command.Start(); err != nil {
		return fmt.Errorf("start journalctl: %w", err)
	}
	lines := bufio.NewScanner(output)
	lines.Buffer(nil, longestEntry)
	for lines.Scan() {
		each(lines.Bytes())
	}
	if ctx.Err() != nil {
		go func() { _ = command.Wait() }()
		return ctx.Err()
	}
	if err := command.Wait(); err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(complaint.String()))
	}
	return lines.Err()
}
