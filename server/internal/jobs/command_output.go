package jobs

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/charmbracelet/x/ansi"
	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/jobs/store"
)

const keptOutputs = 10

func plainText(printed string) string {
	lines := strings.Split(strings.ReplaceAll(ansi.Strip(printed), "\r\n", "\n"), "\n")
	for index, line := range lines {
		line = strings.TrimRight(line, "\r")
		line = line[strings.LastIndexByte(line, '\r')+1:]
		lines[index] = strings.Map(func(character rune) rune {
			if unicode.IsControl(character) && character != '\t' {
				return -1
			}
			return character
		}, line)
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

func lastLine(text string) string {
	for _, line := range slices.Backward(strings.Split(text, "\n")) {
		if shown := strings.TrimSpace(line); shown != "" {
			return shown
		}
	}
	return ""
}

func (s *Service) storeEnd(ctx context.Context, queries *store.Queries, jobID, runID uuid.UUID, end *commandEnd) error {
	if end == nil {
		return nil
	}
	if end.exitCode != nil {
		if err := queries.StoreExitCode(ctx, store.StoreExitCodeParams{JobID: jobID, ID: runID, ExitCode: *end.exitCode}); err != nil {
			return fmt.Errorf("store how a command ended: %w", err)
		}
	}
	if end.output == "" {
		return nil
	}
	if err := queries.StoreOutput(ctx, store.StoreOutputParams{JobID: jobID, RunID: runID, Text: end.output, LeftOut: end.leftOut}); err != nil {
		return fmt.Errorf("store what a command printed: %w", err)
	}
	if err := queries.TrimOutputs(ctx, store.TrimOutputsParams{JobID: jobID, Keep: keptOutputs}); err != nil {
		return fmt.Errorf("forget what older runs printed: %w", err)
	}
	return nil
}

func (s *Service) markOutputs(ctx context.Context, jobIDs []uuid.UUID, runs []JobRun) error {
	if len(jobIDs) == 0 || len(runs) == 0 {
		return nil
	}
	ended := make([]uuid.UUID, 0, len(runs))
	for _, run := range runs {
		ended = append(ended, uuid.MustParse(run.ID))
	}
	kept, err := s.queries.ListKeptOutputs(ctx, store.ListKeptOutputsParams{JobIds: jobIDs, RunIds: ended})
	if err != nil {
		return fmt.Errorf("read which runs still have what they printed: %w", err)
	}
	for index := range runs {
		runs[index].HasOutput = slices.ContainsFunc(kept, func(id uuid.UUID) bool { return id.String() == runs[index].ID })
	}
	return nil
}

func (s *Service) readOutput(ctx context.Context, input *OutputInput) (*core.Output[JobOutput], error) {
	if _, err := personOf(ctx); err != nil {
		return nil, err
	}
	jobID, err := parseID(input.JobID)
	if err != nil {
		return nil, err
	}
	runID, err := parseID(input.RunID)
	if err != nil {
		return nil, err
	}
	if live, found := s.live.of(runID); found {
		return &core.Output[JobOutput]{Body: live.shown()}, nil
	}
	kept, err := s.queries.GetOutput(ctx, store.GetOutputParams{JobID: jobID, RunID: runID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, huma.Error404NotFound("what this run printed is not kept")
	}
	if err != nil {
		return nil, fmt.Errorf("read what a command printed: %w", err)
	}
	return &core.Output[JobOutput]{Body: JobOutput{Text: kept.Text, LeftOut: kept.LeftOut}}, nil
}
