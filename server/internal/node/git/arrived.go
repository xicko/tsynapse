package git

import (
	"context"
	"errors"
	"fmt"
	"slices"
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
	isHere, err := p.madeIn(ctx, folder)
	if err != nil {
		return Commits{}, err
	}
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

func (p Program) madeIn(ctx context.Context, folder string) (isHere func(commit string) bool, err error) {
	moves, err := p.lines(ctx, call{folder: folder, arguments: []string{
		"log", "--walk-reflogs", "--max-count=" + mostMoves, "--date=unix", "--no-show-signature", "--no-color", "--format=%H %ct %gd", "HEAD",
	}})
	if err != nil {
		return nil, err
	}
	here := make(map[string]bool, len(moves))
	for _, move := range moves {
		parts := strings.Fields(move)
		if len(parts) != partsOfMove {
			return nil, errJournal
		}
		if parts[2] == "HEAD@{"+parts[1]+"}" {
			here[parts[0]] = true
		}
	}
	return func(commit string) bool { return len(moves) == 0 || here[commit] }, nil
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
