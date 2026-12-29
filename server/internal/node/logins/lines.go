//go:build linux || darwin

package logins

import (
	"bufio"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/printed"
)

const (
	longestEntry = 1 << 20
	mostPatience = time.Second
)

func eachLine(ctx context.Context, command *exec.Cmd, each func(line []byte)) error {
	command.WaitDelay = mostPatience
	complaint := &printed.Ends{}
	command.Stderr = complaint
	output, err := command.StdoutPipe()
	if err != nil {
		return fmt.Errorf("open the output of %s: %w", command.Path, err)
	}
	if err := command.Start(); err != nil {
		return fmt.Errorf("start %s: %w", command.Path, err)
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
