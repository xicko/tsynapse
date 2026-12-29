package vitals

import (
	"context"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	endAction  = "device.program.end"
	endTimeout = 15 * time.Second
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
			read.Items = append(read.Items, RunningProgram{Name: name, Processes: program.Processes, Percent: program.Percent, MemoryBytes: program.MemoryBytes, CanEnd: program.CanEnd})
		}
	}
	return &core.Output[RunningPrograms]{Body: read}, nil
}

func (s *Service) endProgram(ctx context.Context, input *endInput) (*core.Output[ProgramEnded], error) {
	if err := s.requireOwner(ctx, input.DeviceID, onlyOwner); err != nil {
		return nil, err
	}
	ctx = context.WithoutCancel(ctx)
	var told nodelink.ProgramEnded
	err := s.askToEnd(ctx, input.DeviceID, nodelink.EndProgram{Name: input.Body.Name, Force: input.Body.Force}, &told)
	action, outcome := endAction, core.Succeeded
	if input.Body.Force {
		action += ".forced"
	}
	if err != nil || told.Left > 0 {
		outcome = core.Failed
	}
	if auditErr := s.audit.Record(ctx, action, input.DeviceID, outcome); auditErr != nil {
		s.logger.Error("record the end of a program", "device", input.DeviceID, "error", auditErr)
	}
	if err != nil {
		return nil, core.NodeError(err)
	}
	return &core.Output[ProgramEnded]{Body: ProgramEnded{Left: max(0, told.Left)}}, nil
}

func (s *Service) askToEnd(ctx context.Context, deviceID string, wanted nodelink.EndProgram, told *nodelink.ProgramEnded) error {
	ctx, cancel := context.WithTimeout(ctx, endTimeout)
	defer cancel()
	return s.nodes.Call(ctx, deviceID, nodelink.MethodEndProgram, wanted, told)
}

func shortName(told string) string { return printable(told, nodelink.LongestProgramName) }

func printable(told string, most int) string {
	return shorten.First(strings.TrimSpace(strings.Map(func(character rune) rune {
		if !unicode.IsPrint(character) {
			return -1
		}
		return character
	}, told)), most)
}
