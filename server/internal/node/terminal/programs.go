package terminal

import (
	"context"
	"encoding/json"
	"errors"
	"runtime"

	"github.com/xicko/tsynapse/server/internal/node/processes"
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
			Name: program.Name, Processes: program.Processes, Percent: program.Processor, MemoryBytes: program.Memory, CanEnd: program.CanEnd,
		})
	}
	return told, nil
}

func (e *Executor) endProgram(ctx context.Context, body json.RawMessage) (nodelink.ProgramEnded, error) {
	var request nodelink.EndProgram
	if err := json.Unmarshal(body, &request); err != nil || request.Name == "" {
		return nodelink.ProgramEnded{}, nodelink.Errorf(nodelink.CodeInvalid, "the request to end a program is not valid")
	}
	left, err := e.programs.End(ctx, request.Name, request.Force)
	switch {
	case errors.Is(err, processes.ErrNotRunning):
		return nodelink.ProgramEnded{}, nodelink.Errorf(nodelink.CodeNotFound, "this program is not running any more")
	case errors.Is(err, processes.ErrNeeded):
		return nodelink.ProgramEnded{}, nodelink.Errorf(nodelink.CodeForbidden, "this computer or its connection needs this program")
	}
	return nodelink.ProgramEnded{Left: left}, err
}
