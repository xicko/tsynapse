package packages

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	largestAnswer = 8 << 20
	pipeGrace     = 200 * time.Millisecond
)

var errTooLong = errors.New("the list is too long")

type answer struct {
	text bytes.Buffer
}

func (a *answer) Write(data []byte) (int, error) {
	if a.text.Len()+len(data) > largestAnswer {
		return 0, errTooLong
	}
	return a.text.Write(data)
}

func ask(ctx context.Context, program string, arguments ...string) (string, error) {
	said := &answer{}
	command := exec.CommandContext(ctx, program)
	command.Args = append(command.Args, arguments...)
	command.Env = append(slices.DeleteFunc(os.Environ(), func(entry string) bool { return strings.HasPrefix(entry, "TSYN_") }), "LC_ALL=C")
	command.Stdout = said
	command.WaitDelay = pipeGrace
	apart(command)
	if err := command.Start(); err != nil {
		return "", fmt.Errorf("start %s: %w", filepath.Base(program), err)
	}
	stepBack(command.Process)
	if err := command.Wait(); err != nil {
		return "", fmt.Errorf("ask %s: %w", filepath.Base(program), err)
	}
	return said.text.String(), nil
}
