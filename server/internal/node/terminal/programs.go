package terminal

import (
	"context"
	"runtime"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (e *Executor) largestPrograms(ctx context.Context) (nodelink.RunningPrograms, error) {
	largest, err := e.programs.Largest(ctx)
	if err != nil {
		return nodelink.RunningPrograms{}, err
	}
	told := nodelink.RunningPrograms{Items: make([]nodelink.RunningProgram, 0, len(largest)), OwnOnly: runtime.GOOS == "darwin"}
	for _, program := range largest {
		told.Items = append(told.Items, nodelink.RunningProgram{
			Name: program.Name, Processes: program.Processes, Percent: program.Processor, MemoryBytes: program.Memory,
		})
	}
	return told, nil
}
