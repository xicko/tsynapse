package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/git"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	filesListed  = 1000
	pathsListed  = 512 << 10
	nestedListed = 50
	fileDiff     = 200 << 10
)

var kindNames = map[git.Kind]string{
	git.Changed: kindChange,
	git.Created: kindCreate,
	git.Deleted: kindDelete,
	git.Moved:   kindMove,
}

var (
	errSlow      = nodelink.Errorf(nodelink.CodeUnavailable, "the repository of this session answers too slowly")
	errNoSession = nodelink.Errorf(nodelink.CodeInvalid, "the session is not valid")
)

func (e *Executor) changes(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var asked nodelink.AgentChangesAsk
	if err := json.Unmarshal(body, &asked); err != nil || !isPlainID(asked.SessionID) {
		return nil, errNoSession
	}
	return e.compared(ctx, asked.SessionID, func(ctx context.Context, program git.Program, baseline git.Baseline) (git.Changes, time.Time, error) {
		folder := e.tracker.folderOf(asked.SessionID)
		span, isJoined, err := e.tracker.sinceTheBeginning(ctx, program, asked.SessionID, baseline)
		if err != nil {
			return git.Changes{}, baseline.Taken, err
		}
		if !isJoined {
			found, err := program.Changes(ctx, folder, baseline)
			return found, baseline.Taken, err
		}
		found, err := program.Between(ctx, folder, baseline, span.from, span.to)
		found.LeftOut = span.leftOut
		return found, baseline.Taken, err
	})
}

func (e *Executor) compared(ctx context.Context, sessionID string, compare func(ctx context.Context, program git.Program, baseline git.Baseline) (git.Changes, time.Time, error)) (any, error) {
	ctx, cancel := context.WithTimeout(ctx, comparePatience)
	defer cancel()
	var found git.Changes
	var since time.Time
	known, err := e.compareFolder(ctx, sessionID, func(program git.Program, baseline git.Baseline) (err error) {
		found, since, err = compare(ctx, program, baseline)
		return err
	})
	var refused *nodelink.Error
	switch {
	case errors.As(err, &refused):
		return nil, refused
	case err != nil:
		return nodelink.AgentChanges{Obstacle: e.obstacle(sessionID, err), Since: known.Baseline.Taken}, nil
	case known.Obstacle != "":
		return nodelink.AgentChanges{Obstacle: known.Obstacle}, nil
	}
	return listed(found, since), nil
}

func (e *Executor) obstacle(sessionID string, err error) string {
	if errors.Is(err, os.ErrNotExist) {
		return nodelink.ObstacleNoFolder
	}
	reason := obstacleOf(err)
	if reason != nodelink.ObstacleNotBegun {
		e.logger.Warn("the changes of a session cannot be shown", "session", sessionID, "reason", reason, "error", withoutPath(err))
	}
	return reason
}

func (e *Executor) compareFolder(ctx context.Context, sessionID string, compare func(program git.Program, baseline git.Baseline) error) (record, error) {
	release, err := e.tracker.hold(ctx, sessionID)
	if err != nil {
		return record{}, err
	}
	defer release()
	known, err := e.tracker.load(sessionID)
	if err != nil || known.Obstacle != "" {
		return known, err
	}
	if _, err := os.Stat(known.Baseline.Folder); err != nil {
		return known, err
	}
	_, _ = e.openFolders()
	folder, err := allowedDirectory(e.allowed(), known.Baseline.Folder)
	if err != nil {
		return known, err
	}
	if folder != known.Baseline.Folder {
		return known, os.ErrNotExist
	}
	program, err := e.git(ctx)
	if err != nil {
		return known, err
	}
	return known, compare(program, known.Baseline)
}

func listed(found git.Changes, since time.Time) nodelink.AgentChanges {
	answer := nodelink.AgentChanges{Since: since, LeftOut: found.LeftOut, Nested: found.Nested[:min(len(found.Nested), nestedListed)]}
	room := pathsListed
	for _, file := range found.Files {
		answer.Added += file.Added
		answer.Removed += file.Removed
		room -= len(file.Path) + len(file.From)
		if len(answer.Files) >= filesListed || room < 0 {
			answer.Unlisted++
			continue
		}
		shown := nodelink.AgentChangedFile{
			Kind: kindNames[file.Kind], Path: file.Path, From: file.From, Added: file.Added, Removed: file.Removed,
			Version: versionOf(file),
		}
		switch {
		case file.Large:
			shown.Hidden = nodelink.HiddenLarge
		case file.Binary:
			shown.Hidden = nodelink.HiddenBinary
		}
		answer.Files = append(answer.Files, shown)
	}
	return answer
}

func versionOf(file git.File) string {
	if file.Now == (git.Mark{}) {
		return file.Content
	}
	return fmt.Sprintf("%x.%x", file.Now.Changed, file.Now.Size)
}

func (e *Executor) diff(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var asked nodelink.AgentDiff
	if err := json.Unmarshal(body, &asked); err != nil || !isPlainID(asked.SessionID) {
		return nil, errNoSession
	}
	return e.comparedFile(ctx, asked, func(ctx context.Context, program git.Program, baseline git.Baseline) ([]string, error) {
		folder := e.tracker.folderOf(asked.SessionID)
		span, isJoined, err := e.tracker.sinceTheBeginning(ctx, program, asked.SessionID, baseline)
		if err != nil {
			return nil, err
		}
		if !isJoined {
			return program.Diff(ctx, folder, baseline, asked.Path, asked.From)
		}
		return program.DiffBetween(ctx, folder, baseline, span.from, span.to, asked.Path, asked.From)
	})
}

func (e *Executor) comparedFile(ctx context.Context, asked nodelink.AgentDiff, compare func(ctx context.Context, program git.Program, baseline git.Baseline) ([]string, error)) (any, error) {
	ctx, cancel := context.WithTimeout(ctx, comparePatience)
	defer cancel()
	var lines []string
	known, err := e.compareFolder(ctx, asked.SessionID, func(program git.Program, baseline git.Baseline) (err error) {
		lines, err = compare(ctx, program, baseline)
		return err
	})
	var refused *nodelink.Error
	switch {
	case errors.As(err, &refused):
		return nil, refused
	case errors.Is(err, git.ErrPath):
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the path is not a file of this session")
	case errors.Is(err, context.DeadlineExceeded):
		return nil, errSlow
	case known.Obstacle != "" || errors.Is(err, errNotTracked) || errors.Is(err, os.ErrNotExist):
		return nil, nodelink.Errorf(nodelink.CodeNotFound, "the changes of this session are not known")
	case err != nil:
		e.logger.Warn("a changed file cannot be shown", "session", asked.SessionID, "error", withoutPath(err))
		return nil, nodelink.Errorf(nodelink.CodeInternal, "Git could not compare this file")
	}
	return fileChange(asked, lines), nil
}

func fileChange(asked nodelink.AgentDiff, lines []string) nodelink.AgentChange {
	change := nodelink.AgentChange{Kind: kindChange, Path: asked.Path, From: asked.From}
	if len(lines) > 0 {
		switch {
		case asked.From != "":
			change.Kind = kindMove
		case strings.HasPrefix(lines[0], "@@ -0,0 "):
			change.Kind = kindCreate
		case strings.Contains(lines[0], " +0,0 @@"):
			change.Kind = kindDelete
		}
	}
	change.Added, change.Removed = counted(lines)
	for index, line := range lines {
		lines[index] = strings.TrimSuffix(line, "\r")
	}
	change.Diff, change.Omitted = boundedDiff(lines, fileDiff)
	return change
}

func (e *Executor) gone(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.AgentGone
	if err := json.Unmarshal(body, &request); err != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the session is not valid")
	}
	if e.isAtWork(request.SessionID) {
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "the agent still runs")
	}
	return nil, e.leave(ctx, request.SessionID)
}

func (e *Executor) leave(ctx context.Context, sessionID string) error {
	return errors.Join(e.tracker.forget(ctx, sessionID), e.leaveWorktree(ctx, sessionID), e.questions.remove(sessionID))
}

func (e *Executor) followed() []string {
	sessions := e.tracker.tracked()
	for _, sessionID := range slices.Concat(e.worktrees.sessions(), e.questions.sessions()) {
		if !slices.Contains(sessions, sessionID) {
			sessions = append(sessions, sessionID)
		}
	}
	return sessions
}

func (e *Executor) forgetGone(ctx context.Context, sessions []string) {
	for _, sessionID := range sessions {
		if e.isAtWork(sessionID) {
			continue
		}
		if err := e.leave(ctx, sessionID); err != nil {
			e.logger.Warn("the beginning of a session that the hub no longer has stays", "session", sessionID, "error", err)
		}
	}
}
