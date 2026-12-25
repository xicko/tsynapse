package trial

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/node/processes"
	"github.com/xicko/tsynapse/server/internal/node/throttle"
)

const (
	throttleName = "tsynapse-try"
	loadMargin   = time.Minute
	untilTheEnd  = -1
)

type Plan struct {
	Program  string
	Limits   []int
	Length   time.Duration
	InTurns  bool
	Command  []string
	Output   io.Writer
	Messages *os.File
	Logger   *slog.Logger
}

type part struct {
	name    string
	command *exec.Cmd
	tree    *processes.Tree
	place   *throttle.Place
}

type trial struct {
	plan     Plan
	throttle *throttle.Throttle
	parts    []*part
	late     *lateness
	ended    chan error
	taken    float64
	over     time.Duration
}

func Run(ctx context.Context, plan Plan) error {
	opened := &trial{plan: plan, late: watchLateness(), ended: make(chan error, 1)}
	defer opened.late.close()
	opened.throttle = throttle.New(throttleName, plan.Logger)
	if plan.InTurns {
		opened.throttle = throttle.InTurns(plan.Logger)
	}
	opened.throttle.Set(ctx, plan.Limits[0])
	defer opened.end()
	if err := opened.begin(ctx); err != nil {
		return err
	}
	opened.printHead(ctx)
	if err := opened.hold(ctx); err != nil {
		return err
	}
	if problem := opened.throttle.Problem(); problem != nil {
		return fmt.Errorf("the limit does not hold: %w", problem)
	}
	return nil
}

func (t *trial) begin(ctx context.Context) error {
	if len(t.plan.Command) > 0 {
		err := t.start(ctx, "command", t.plan.Command[0], t.plan.Command[1:]...)
		if err == nil {
			go func() { t.ended <- t.parts[0].command.Wait() }()
		}
		return err
	}
	length := (time.Duration(len(t.plan.Limits))*(t.plan.Length+time.Second) + loadMargin).String()
	most := processes.Processors()
	if err := t.start(ctx, "first", t.plan.Program, LoadCommand, crowd, strconv.Itoa(most), length); err != nil {
		return err
	}
	return t.start(ctx, "second", t.plan.Program, LoadCommand, crowd, strconv.Itoa(most/2+1), length)
}

func (t *trial) start(ctx context.Context, name, program string, arguments ...string) error {
	mark := uuid.NewString()
	started := &part{name: name, command: exec.CommandContext(ctx, program)}
	started.command.Args = append(started.command.Args, arguments...)
	started.command.Env = append(os.Environ(), processes.Mark(mark))
	started.command.Stdout, started.command.Stderr = t.plan.Messages, t.plan.Messages
	processes.Prepare(started.command)
	if err := started.command.Start(); err != nil {
		return fmt.Errorf("start %s: %w", name, err)
	}
	started.place = t.throttle.Enter(ctx, name, mark, started.command.Process.Pid)
	tree, err := processes.Follow(started.command, mark, func(map[int]int64) {})
	if err != nil {
		_ = started.command.Process.Kill()
		return fmt.Errorf("follow %s: %w", name, err)
	}
	started.tree = tree
	started.place.Follow(tree)
	t.parts = append(t.parts, started)
	return nil
}

func (t *trial) end() {
	for _, one := range t.parts {
		one.place.Leave()
		one.tree.Kill()
		one.tree.Close()
		if len(t.plan.Command) == 0 {
			_ = one.command.Wait()
		}
	}
}

func (t *trial) hold(ctx context.Context) error {
	for _, percent := range t.plan.Limits {
		t.throttle.Set(ctx, percent)
		if isOver, err := t.measure(ctx, percent, 1); isOver || err != nil {
			return err
		}
	}
	if len(t.plan.Command) == 0 {
		return nil
	}
	_, err := t.measure(ctx, t.plan.Limits[len(t.plan.Limits)-1], untilTheEnd)
	t.printAverage()
	return err
}

func (t *trial) measure(ctx context.Context, percent, rows int) (isOver bool, err error) {
	meter, trees := &processes.Meter{}, map[string]*processes.Tree{}
	for _, one := range t.parts {
		trees[one.name] = one.tree
	}
	if _, err := meter.Read(ctx, trees); err != nil {
		return false, err
	}
	t.late.take()
	for row := 0; row != rows; row++ {
		if isOver, err := t.rest(ctx); isOver || err != nil {
			return isOver, err
		}
		reading, err := meter.Read(ctx, trees)
		if err != nil {
			return false, err
		}
		t.printRow(percent, reading)
	}
	return false, nil
}

func (t *trial) rest(ctx context.Context) (isOver bool, err error) {
	select {
	case <-ctx.Done():
		return false, context.Cause(ctx)
	case err := <-t.ended:
		if err != nil {
			return true, fmt.Errorf("the command ended: %w", err)
		}
		return true, nil
	case <-time.After(t.plan.Length):
		return false, nil
	}
}
