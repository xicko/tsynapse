package vitals

import (
	"context"
	"net/http"
	"strings"
	"unicode"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (s *Service) programs(ctx context.Context, input *vitalsInput) (*core.Output[RunningPrograms], error) {
	if err := s.requireOwner(ctx, input.DeviceID, onlyOwner); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()
	var told nodelink.RunningPrograms
	err := s.nodes.Call(ctx, input.DeviceID, nodelink.MethodRunningPrograms, struct{}{}, &told)
	if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return nil, core.Problem(http.StatusConflict, problemTooOld, "tsynapse on this computer is too old to list its programs")
	}
	if err != nil {
		return nil, core.NodeError(err)
	}
	read := RunningPrograms{Items: make([]RunningProgram, 0, len(told.Items)), OwnOnly: told.OwnOnly}
	for _, program := range told.Items[:min(len(told.Items), nodelink.MostRunningPrograms)] {
		if name := shortName(program.Name); name != "" {
			read.Items = append(read.Items, RunningProgram{Name: name, Processes: program.Processes, Percent: program.Percent, MemoryBytes: program.MemoryBytes})
		}
	}
	return &core.Output[RunningPrograms]{Body: read}, nil
}

func shortName(told string) string {
	name := []rune(strings.TrimSpace(strings.Map(func(character rune) rune {
		if !unicode.IsPrint(character) {
			return -1
		}
		return character
	}, told)))
	return string(name[:min(len(name), nodelink.LongestProgramName)])
}
