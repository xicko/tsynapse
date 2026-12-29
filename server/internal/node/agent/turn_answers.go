package agent

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/git"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (e *Executor) turns(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var asked nodelink.AgentTurnsAsk
	if err := json.Unmarshal(body, &asked); err != nil || !isPlainID(asked.SessionID) {
		return nil, errNoSession
	}
	ctx, cancel := within(ctx, comparePatience)
	defer cancel()
	release, err := e.tracker.hold(ctx, asked.SessionID)
	if err != nil {
		return nil, errSlow
	}
	defer release()
	known, err := e.tracker.load(asked.SessionID)
	if err != nil {
		return nodelink.AgentTurns{Obstacle: e.obstacle(asked.SessionID, err)}, nil
	}
	if known.Obstacle != "" {
		return nodelink.AgentTurns{Obstacle: known.Obstacle}, nil
	}
	kept, err := e.tracker.turnsOf(asked.SessionID)
	if err != nil {
		return nodelink.AgentTurns{Obstacle: e.obstacle(asked.SessionID, err)}, nil
	}
	answer := nodelink.AgentTurns{Since: known.Baseline.Taken, Apart: e.worksApart(ctx, known.Baseline.Folder)}
	for _, turn := range kept.Turns {
		answer.Turns = append(answer.Turns, nodelink.AgentTurn{
			Number: turn.Number, Last: turn.Last, Prompt: turn.Prompt, Began: turn.Began, Ended: turn.Ended,
			Files: turn.Files, Added: turn.Added, Removed: turn.Removed, TakesBack: turn.TakesBack, TakesBackLast: turn.TakesBackLast,
		})
	}
	return answer, nil
}

func (e *Executor) worksApart(ctx context.Context, folder string) bool {
	program, err := e.git(ctx)
	if err != nil {
		return false
	}
	isApart, err := program.IsApart(ctx, folder)
	return err == nil && isApart
}

type span struct {
	from    git.Snapshot
	to      git.Snapshot
	since   time.Time
	leftOut int64
}

func (t *tracker) spanOf(ctx context.Context, program git.Program, sessionID string, baseline git.Baseline, asked nodelink.AgentSpan) (span, error) {
	found, err := t.wholeSpanOf(ctx, program, sessionID, baseline, asked)
	if err == nil {
		found.from, found.leftOut = t.apart(ctx, program, sessionID, baseline, found.from, found.to)
	}
	return found, err
}

func (t *tracker) wholeSpanOf(ctx context.Context, program git.Program, sessionID string, baseline git.Baseline, asked nodelink.AgentSpan) (span, error) {
	kept, err := t.turnsOf(sessionID)
	if err != nil {
		return span{}, err
	}
	number := max(asked.Turn, asked.After)
	index := slices.IndexFunc(kept.Turns, func(turn turn) bool { return turn.Number <= number && number <= turn.last() })
	if index < 0 {
		return span{}, errNoTurn
	}
	turn := kept.Turns[index]
	found := span{from: turn.From, since: turn.Began}
	switch {
	case asked.Turn > 0 && turn.To != nil:
		found.to = *turn.To
		return found, nil
	case asked.Turn == 0 && turn.To != nil && number == turn.last():
		found.from, found.since = *turn.To, turn.Ended
	}
	found.to, err = program.Snapshot(ctx, t.folderOf(sessionID), baseline)
	return found, err
}

func (e *Executor) turnChanges(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var asked nodelink.AgentTurnChangesAsk
	if err := json.Unmarshal(body, &asked); err != nil || !isPlainID(asked.SessionID) {
		return nil, errNoSession
	}
	return e.compared(ctx, asked.SessionID, func(ctx context.Context, program git.Program, baseline git.Baseline) (git.Changes, time.Time, error) {
		span, err := e.tracker.spanOf(ctx, program, asked.SessionID, baseline, asked.AgentSpan)
		if err != nil {
			return git.Changes{}, span.since, err
		}
		found, err := program.Between(ctx, e.tracker.folderOf(asked.SessionID), baseline, span.from, span.to)
		found.LeftOut = span.leftOut
		return found, span.since, err
	})
}

func (e *Executor) turnDiff(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var asked nodelink.AgentTurnDiff
	if err := json.Unmarshal(body, &asked); err != nil || !isPlainID(asked.SessionID) {
		return nil, errNoSession
	}
	return e.comparedFile(ctx, asked.AgentDiff, func(ctx context.Context, program git.Program, baseline git.Baseline) ([]string, error) {
		span, err := e.tracker.spanOf(ctx, program, asked.SessionID, baseline, asked.AgentSpan)
		if err != nil {
			return nil, err
		}
		return program.DiffBetween(ctx, e.tracker.folderOf(asked.SessionID), baseline, span.from, span.to, asked.Path, asked.From)
	})
}
