package filesearch

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	longestPath    = 64 << 10
	longestProblem = 1 << 10
	untilKilled    = 200 * time.Millisecond
)

type list struct {
	source  nodelink.FileSource
	program string
	begin   func(command *exec.Cmd, words []string)
	path    func(line string) (string, bool)
	nothing func(err error, problem string) bool
}

func (l list) ask(ctx context.Context, caught *catch) error {
	if l.program == "" {
		return errNoList
	}
	command := commandFor(ctx, l.program)
	l.begin(command, caught.wanted.words)
	problem := &beginning{}
	command.Stderr = problem
	output, err := command.StdoutPipe()
	if err != nil {
		return fmt.Errorf("ask %s: %w", l.source, err)
	}
	if err := command.Start(); err != nil {
		return fmt.Errorf("ask %s: %w", l.source, err)
	}
	reading := l.read(output, caught)
	ended := command.Wait()
	switch {
	case ctx.Err() != nil:
		return fmt.Errorf("ask %s: %w", l.source, ctx.Err())
	case ended != nil && l.nothing != nil && l.nothing(ended, problem.text.String()):
		return reading
	default:
		return errors.Join(reading, ended)
	}
}

func commandFor(ctx context.Context, program string) *exec.Cmd {
	command := exec.CommandContext(ctx, program)
	command.Env = os.Environ()
	command.WaitDelay = untilKilled
	return command
}

func (l list) read(output io.Reader, caught *catch) error {
	lines := bufio.NewScanner(output)
	lines.Buffer(nil, longestPath)
	lines.Split(untilNull)
	for lines.Scan() {
		line := lines.Text()
		if l.path != nil {
			path, isFile := l.path(line)
			if !isFile {
				continue
			}
			line = path
		}
		caught.take(line)
	}
	if err := lines.Err(); err != nil {
		_, _ = io.Copy(io.Discard, output)
		return fmt.Errorf("read the answer of %s: %w", l.source, err)
	}
	return nil
}

func untilNull(data []byte, atEnd bool) (advance int, token []byte, err error) {
	if end := bytes.IndexByte(data, 0); end >= 0 {
		return end + 1, data[:end], nil
	}
	if atEnd && len(data) > 0 {
		return len(data), nil, nil
	}
	return 0, nil, nil
}

type beginning struct{ text strings.Builder }

func (b *beginning) Write(data []byte) (int, error) {
	if room := longestProblem - b.text.Len(); room > 0 {
		b.text.Write(data[:min(room, len(data))])
	}
	return len(data), nil
}
