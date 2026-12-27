package git

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

const (
	mostMoves   = "2000"
	partsOfMove = 3
)

var errJournal = errors.New("git wrote its journal in an unknown way")

type Commits struct {
	Made   int64
	Pushed int64

	elsewhere []string
}

func (p Program) commitsBetween(ctx context.Context, folder string, from, now Snapshot) (Commits, error) {
	if from.Commit == "" || now.Commit == "" || from.Commit == now.Commit {
		return Commits{}, nil
	}
	sinceThen := []string{"rev-list", now.Commit, "--not", from.Commit}
	all, err := p.lines(ctx, call{folder: folder, arguments: sinceThen})
	if err != nil || len(all) == 0 {
		return Commits{}, err
	}
	loose, err := p.lines(ctx, call{folder: folder, arguments: append(sinceThen, "--remotes")})
	if err != nil {
		return Commits{}, err
	}
	moves, err := p.journal(ctx, folder)
	if err != nil {
		return Commits{}, err
	}
	isHere := moves.made()
	var found Commits
	for _, commit := range all {
		switch {
		case !isHere(commit):
			found.elsewhere = append(found.elsewhere, commit)
		case slices.Contains(loose, commit):
			found.Made++
		default:
			found.Made++
			found.Pushed++
		}
	}
	return found, nil
}

type move struct {
	commit  string
	parents []string
	at      int64
	isMade  bool
}

type journal []move

func (p Program) journal(ctx context.Context, folder string) (journal, error) {
	lines, err := p.lines(ctx, call{folder: folder, arguments: []string{
		"log", "--walk-reflogs", "--max-count=" + mostMoves, "--date=unix", "--no-show-signature", "--no-color", "--format=%H %gd %ct %P", "HEAD",
	}})
	if err != nil {
		return nil, err
	}
	moves := make(journal, 0, len(lines))
	for _, line := range lines {
		parts := strings.Fields(line)
		if len(parts) < partsOfMove {
			return nil, errJournal
		}
		written := strings.TrimSuffix(strings.TrimPrefix(parts[1], "HEAD@{"), "}")
		at, err := strconv.ParseInt(written, 10, 64)
		if err != nil {
			return nil, errors.Join(errJournal, err)
		}
		moves = append(moves, move{commit: parts[0], parents: parts[partsOfMove:], at: at, isMade: written == parts[2]})
	}
	return moves, nil
}

func (j journal) made() (isHere func(commit string) bool) {
	here := make(map[string]bool, len(j))
	for _, move := range j {
		if move.isMade {
			here[move.commit] = true
		}
	}
	return func(commit string) bool { return len(j) == 0 || here[commit] }
}

func (p Program) touchedBy(ctx context.Context, folder string, commits []string) (map[string]bool, error) {
	touched := map[string]bool{}
	if len(commits) == 0 {
		return touched, nil
	}
	output, err := p.read(ctx, call{
		folder:    folder,
		arguments: []string{"diff-tree", "--stdin", "-r", "-z", "--root", "--no-commit-id", "--name-only", "--no-renames", "--no-relative"},
		input:     []byte(strings.Join(commits, "\n") + "\n"),
	})
	if err != nil {
		return nil, fmt.Errorf("list what other commits changed: %w", err)
	}
	for _, path := range records(output) {
		touched[path] = true
	}
	return touched, nil
}

func (p Program) lines(ctx context.Context, asked call) ([]string, error) {
	output, err := p.read(ctx, asked)
	if err != nil {
		return nil, fmt.Errorf("list commits: %w", err)
	}
	if len(output) == 0 {
		return nil, nil
	}
	return strings.Split(strings.TrimSuffix(string(output), "\n"), "\n"), nil
}
