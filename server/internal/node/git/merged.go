package git

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

var usualMains = []string{"main", "master"}

func (p Program) CountUnmerged(ctx context.Context, folder, commit string) (count int64, hasMain bool, err error) {
	_, main, err := p.remoteMain(ctx, folder)
	if err != nil || main == "" {
		return 0, false, err
	}
	output, err := p.read(ctx, call{folder: folder, arguments: []string{"rev-list", "--count", commit, "--not", main}})
	if err != nil {
		return 0, false, fmt.Errorf("count the commits that are not merged: %w", err)
	}
	count, err = strconv.ParseInt(strings.TrimSpace(string(output)), 10, 64)
	return count, err == nil, err
}

func (p Program) IsMainBranch(ctx context.Context, folder, branch string) (bool, error) {
	if branch == "" || slices.Contains(usualMains, branch) {
		return branch != "", nil
	}
	name, _, err := p.remoteMain(ctx, folder)
	return name == branch, err
}

func (p Program) remoteMain(ctx context.Context, folder string) (name, commit string, err error) {
	names, err := p.remotes(ctx, folder)
	if err != nil || len(names) == 0 {
		return "", "", err
	}
	home := remoteBranches + chosenRemote(names, usualRemote) + "/"
	var candidates []string
	if chosen, isChosen, err := p.answers(ctx, folder, "symbolic-ref", "--quiet", home+"HEAD"); err != nil {
		return "", "", fmt.Errorf("find the main branch of a remote: %w", err)
	} else if isChosen {
		candidates = append(candidates, strings.TrimPrefix(chosen, home))
	}
	for _, candidate := range slices.Concat(candidates, usualMains) {
		commit, isThere, err := p.answers(ctx, folder, "rev-parse", "--verify", "--quiet", home+candidate+"^{commit}")
		if err != nil {
			return "", "", fmt.Errorf("find the main branch of a remote: %w", err)
		}
		if isThere {
			return candidate, commit, nil
		}
	}
	return "", "", nil
}
