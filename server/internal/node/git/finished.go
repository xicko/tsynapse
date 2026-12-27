package git

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const usualEntry = "H "

var (
	ErrPlaceTaken = errors.New("the folder or the branch is in use again")
	ErrNotClean   = errors.New("git keeps this worktree")

	signsOfWork = []string{
		"rebase-merge", "rebase-apply", "sequencer", "MERGE_HEAD", "CHERRY_PICK_HEAD", "REVERT_HEAD", "BISECT_LOG", "BISECT_START",
	}
)

func (p Program) IsInTheMiddle(ctx context.Context, folder string) (bool, error) {
	place, err := p.Locate(ctx, folder)
	if err != nil {
		return false, err
	}
	for _, sign := range signsOfWork {
		if _, err := os.Lstat(filepath.Join(filepath.Dir(place.index), sign)); !errors.Is(err, fs.ErrNotExist) {
			return err == nil, err
		}
	}
	return false, nil
}

func (p Program) HidesFiles(ctx context.Context, folder string) (bool, error) {
	output, err := p.read(ctx, call{folder: folder, arguments: []string{"ls-files", "-z", "-v"}})
	if err != nil {
		return false, fmt.Errorf("look for files that Git does not compare: %w", err)
	}
	return slices.ContainsFunc(records(output), func(entry string) bool { return !strings.HasPrefix(entry, usualEntry) }), nil
}

func (p Program) RemoveCleanWorktree(ctx context.Context, worktree Worktree) error {
	hooks, err := p.namesIn(ctx, worktree.Path, "hook")
	if err != nil {
		return err
	}
	filters, err := p.namesIn(ctx, worktree.Path, "filter")
	if err != nil {
		return err
	}
	settings := append(hooksOff(hooks), setting{name: "status.showUntrackedFiles", value: "all"})
	for _, name := range filters {
		filter := "filter." + name
		settings = append(settings, setting{name: filter + ".clean"}, setting{name: filter + ".process"}, setting{name: filter + ".required", value: "false"})
	}
	_, err = p.read(ctx, call{folder: worktree.Repository, arguments: []string{"worktree", "remove", "--", worktree.Path}, variables: asVariables(settings)})
	if errors.As(err, new(*failure)) {
		return errors.Join(ErrNotClean, err)
	}
	return err
}

func (p Program) RemoveBranchAt(ctx context.Context, repository, branch, commit string) (isGone bool, err error) {
	err = p.write(ctx, repository, "update-ref", "-d", localBranches+branch, commit)
	var failed *failure
	if errors.As(err, &failed) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("remove a branch that is merged: %w", err)
	}
	return true, nil
}

func (p Program) BringBackWorktree(ctx context.Context, directory string, wanted Worktree, commit string) error {
	if _, err := os.Lstat(wanted.Path); !errors.Is(err, fs.ErrNotExist) {
		return errors.Join(ErrPlaceTaken, err)
	}
	from, err := p.startOf(ctx, wanted, commit)
	if err != nil {
		return err
	}
	if err := p.write(ctx, wanted.Repository, slices.Concat([]string{"worktree", "add", "--no-checkout"}, from(wanted.Path))...); err != nil {
		return fmt.Errorf("make a worktree again: %w", err)
	}
	if err := p.fill(ctx, directory, wanted.Path, commit); err != nil {
		return errors.Join(err, p.RemoveWorktree(context.WithoutCancel(ctx), wanted, false))
	}
	return nil
}

func (p Program) startOf(ctx context.Context, wanted Worktree, commit string) (arguments func(path string) []string, err error) {
	if wanted.Branch == "" {
		return func(path string) []string { return []string{"--detach", "--", path, commit} }, nil
	}
	known, isThere, err := p.answers(ctx, wanted.Repository, "rev-parse", "--verify", "--quiet", localBranches+wanted.Branch+"^{commit}")
	switch {
	case err != nil:
		return nil, fmt.Errorf("look for the branch of a worktree: %w", err)
	case !isThere:
		return func(path string) []string { return []string{"--no-track", "-b", wanted.Branch, "--", path, commit} }, nil
	case known != commit:
		return nil, ErrPlaceTaken
	}
	return func(path string) []string { return []string{"--", path, wanted.Branch} }, nil
}
