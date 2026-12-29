package packages

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/printed"
)

const (
	largestAnswer = 8 << 20
	pipeGrace     = 200 * time.Millisecond
)

func ask(ctx context.Context, program string, arguments ...string) (string, error) {
	said := &printed.Whole{Limit: largestAnswer}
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
	if err := printed.Ended(command.Wait()); err != nil {
		return "", fmt.Errorf("ask %s: %w", filepath.Base(program), err)
	}
	return said.String(), nil
}
