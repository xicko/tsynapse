package git

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

const pushRemote = "--format=%(push:remotename)"

var ErrNoCommit = errors.New("the repository has no commit yet")

type State struct {
	Branch    string
	HasRemote bool
	Remote    string
	Unpushed  int64

	commit string
}

func (p Program) State(ctx context.Context, place Place) (State, error) {
	commit, branch, err := p.current(ctx, place.Folder)
	if err != nil {
		return State{}, err
	}
	if commit == "" {
		return State{}, ErrNoCommit
	}
	state := State{Branch: branch, commit: commit}
	remotes, err := p.remotes(ctx, place.Folder)
	if err != nil || len(remotes) == 0 {
		return state, err
	}
	state.HasRemote = true
	if state.Remote, err = p.pushAddress(ctx, place.Folder, branch, remotes); err != nil {
		return State{}, err
	}
	state.Unpushed, err = p.CountUnpushed(ctx, place.Folder, commit)
	return state, err
}

func (p Program) current(ctx context.Context, folder string) (commit, branch string, err error) {
	if commit, err = p.commitIn(ctx, folder); err != nil {
		return "", "", err
	}
	head, err := p.answers(ctx, folder, "symbolic-ref", "--quiet", "HEAD")
	if err != nil {
		return "", "", fmt.Errorf("find the branch of a folder: %w", err)
	}
	return commit, strings.TrimPrefix(head, localBranches), nil
}

func (p Program) commitIn(ctx context.Context, folder string) (string, error) {
	commit, err := p.answers(ctx, folder, "rev-parse", "--verify", "--quiet", "HEAD^{commit}")
	if err != nil {
		return "", fmt.Errorf("find the commit of a folder: %w", err)
	}
	return commit, nil
}

func (p Program) CountUncommitted(ctx context.Context, directory string, place Place, state State) (int64, error) {
	inside, err := p.prepare(place, directory)
	if err != nil {
		return 0, err
	}
	return inside.fromTop().countChanged(ctx, place, state.commit)
}

func (p Program) answers(ctx context.Context, folder string, arguments ...string) (string, error) {
	output, err := p.read(ctx, call{folder: folder, arguments: arguments})
	var failed *failure
	if errors.As(err, &failed) && failed.code == 1 {
		return "", nil
	}
	return strings.TrimSpace(string(output)), err
}

func (p Program) pushAddress(ctx context.Context, folder, branch string, remotes []string) (string, error) {
	wanted, err := p.pushRemoteOf(ctx, folder, branch)
	if err != nil {
		return "", err
	}
	if wanted != "" && !slices.Contains(remotes, wanted) {
		return addressOf(wanted), nil
	}
	return p.addressAt(ctx, folder, chosenRemote(remotes, wanted))
}

func (p Program) pushRemoteOf(ctx context.Context, folder, branch string) (string, error) {
	if branch == "" {
		return "", nil
	}
	output, err := p.read(ctx, call{folder: folder, arguments: []string{"for-each-ref", pushRemote, localBranches + branch}})
	if err != nil {
		return "", fmt.Errorf("find where a branch goes: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}

func (p Program) CountUnpushed(ctx context.Context, folder, commit string) (int64, error) {
	return p.countCommits(ctx, folder, commit, "--not", "--remotes")
}

func (p Program) countCommits(ctx context.Context, folder string, which ...string) (int64, error) {
	output, err := p.read(ctx, call{folder: folder, arguments: append([]string{"rev-list", "--count"}, which...)})
	if err != nil {
		return 0, fmt.Errorf("count commits: %w", err)
	}
	return strconv.ParseInt(strings.TrimSpace(string(output)), 10, 64)
}
