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
	commit, isThere, err := p.answers(ctx, place.Folder, "rev-parse", "--verify", "--quiet", "HEAD^{commit}")
	if err != nil {
		return State{}, fmt.Errorf("find the commit of a folder: %w", err)
	}
	if !isThere {
		return State{}, ErrNoCommit
	}
	head, _, err := p.answers(ctx, place.Folder, "symbolic-ref", "--quiet", "HEAD")
	if err != nil {
		return State{}, fmt.Errorf("find the branch of a folder: %w", err)
	}
	state := State{Branch: strings.TrimPrefix(head, localBranches), commit: commit}
	remotes, err := p.remotes(ctx, place.Folder)
	if err != nil || len(remotes) == 0 {
		return state, err
	}
	state.HasRemote = true
	if state.Remote, err = p.pushAddress(ctx, place.Folder, head, remotes); err != nil {
		return State{}, err
	}
	state.Unpushed, err = p.CountUnpushed(ctx, place.Folder, commit)
	return state, err
}

func (p Program) CountUncommitted(ctx context.Context, directory string, place Place, state State) (int64, error) {
	inside, err := p.prepare(place, directory)
	if err != nil {
		return 0, err
	}
	return inside.fromTop().countChanged(ctx, place, state.commit)
}

func (p Program) answers(ctx context.Context, folder string, arguments ...string) (answer string, isThere bool, err error) {
	output, err := p.read(ctx, call{folder: folder, arguments: arguments})
	var failed *failure
	if errors.As(err, &failed) && failed.code == 1 {
		return "", false, nil
	}
	return strings.TrimSpace(string(output)), err == nil, err
}

func (p Program) pushAddress(ctx context.Context, folder, head string, remotes []string) (string, error) {
	wanted := ""
	if head != "" {
		output, err := p.read(ctx, call{folder: folder, arguments: []string{"for-each-ref", pushRemote, head}})
		if err != nil {
			return "", fmt.Errorf("find where a branch goes: %w", err)
		}
		wanted = strings.TrimSpace(string(output))
	}
	if wanted != "" && !slices.Contains(remotes, wanted) {
		return addressOf(wanted), nil
	}
	return p.addressAt(ctx, folder, chosenRemote(remotes, wanted))
}

func (p Program) CountUnpushed(ctx context.Context, folder, commit string) (int64, error) {
	output, err := p.read(ctx, call{folder: folder, arguments: []string{"rev-list", "--count", commit, "--not", "--remotes"}})
	if err != nil {
		return 0, fmt.Errorf("count the commits that are not pushed: %w", err)
	}
	return strconv.ParseInt(strings.TrimSpace(string(output)), 10, 64)
}
