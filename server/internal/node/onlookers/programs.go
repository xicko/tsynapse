package onlookers

import (
	"context"
	"fmt"
	"time"

	"github.com/shirou/gopsutil/v4/process"
)

type program struct {
	id   int32
	name string
}

type programs func() ([]program, error)

func argumentsOf(ctx context.Context, id int32) ([]string, error) {
	arguments, err := (&process.Process{Pid: id}).CmdlineSliceWithContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the arguments of a program: %w", err)
	}
	return arguments, nil
}

func startOf(ctx context.Context, id int32) (time.Time, error) {
	began, err := (&process.Process{Pid: id}).CreateTimeWithContext(ctx)
	if err != nil {
		return time.Time{}, fmt.Errorf("read when a program began: %w", err)
	}
	return time.UnixMilli(began), nil
}
