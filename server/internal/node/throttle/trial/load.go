package trial

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/processes"
)

const (
	LoadCommand = "try-limit-load"

	burn     = "burn"
	crowd    = "crowd"
	shortest = 40 * time.Millisecond
)

var errLoad = errors.New("the load takes a kind, a number and a time")

func Load(ctx context.Context, arguments []string) error {
	if len(arguments) != 3 {
		return errLoad
	}
	count, err := strconv.Atoi(arguments[1])
	if err != nil {
		return errLoad
	}
	length, err := time.ParseDuration(arguments[2])
	if err != nil {
		return errLoad
	}
	ctx, stop := context.WithTimeout(ctx, length)
	defer stop()
	switch arguments[0] {
	case burn:
		burnUntil(ctx)
		return nil
	case crowd:
		return gather(ctx, count, length)
	default:
		return errLoad
	}
}

func burnUntil(ctx context.Context) {
	for ctx.Err() == nil {
		for number := 1.0; number < 1e6; number++ {
			_ = number * number
		}
	}
}

func gather(ctx context.Context, count int, length time.Duration) error {
	program, err := os.Executable()
	if err != nil {
		return fmt.Errorf("find this program: %w", err)
	}
	var running sync.WaitGroup
	defer running.Wait()
	for index := range count {
		if index%2 == 0 {
			detached := burner(ctx, program, length)
			processes.Prepare(detached)
			if err := detached.Start(); err != nil {
				return fmt.Errorf("start a part of the load: %w", err)
			}
			running.Go(func() { _ = detached.Wait() })
			continue
		}
		running.Go(func() {
			for ctx.Err() == nil {
				_ = burner(ctx, program, shortest).Run()
			}
		})
	}
	return nil
}

func burner(ctx context.Context, program string, length time.Duration) *exec.Cmd {
	command := exec.CommandContext(ctx, program)
	command.Args = append(command.Args, LoadCommand, burn, "1", length.String())
	return command
}
