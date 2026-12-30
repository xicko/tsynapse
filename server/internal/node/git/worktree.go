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

const (
	arrivingIndex = "index.tsynapse"
	moduleMode    = "160000 "
)

var ErrNoSuchFolder = errors.New("the branch does not have this folder")

type Worktree struct {
	Folder     string `json:"folder"`
	Path       string `json:"path"`
	Repository string `json:"repository"`
	Branch     string `json:"branch"`
}

type Left struct {
	Files        int64
	Commits      int64
	Loose        int64
	Ignored      []string
	IgnoredCount int64
	Builds       []string
}

func (l Left) IsClean() bool {
	return l.Files == 0 && l.Loose == 0 && l.IgnoredCount == 0
}

func (p Program) write(ctx context.Context, folder string, arguments ...string) error {
	quiet, err := p.quietHooks(ctx, folder)
	if err != nil {
		return err
	}
	_, err = p.read(ctx, call{folder: folder, arguments: arguments, variables: quiet})
	return err
}

func (p Program) quietHooks(ctx context.Context, folder string) ([]string, error) {
	hooks, err := p.namesIn(ctx, folder, "hook")
	if err != nil {
		return nil, err
	}
	return asVariables(hooksOff(hooks)), nil
}

func hooksOff(names []string) []setting {
	off := make([]setting, 0, len(names))
	for _, name := range names {
		off = append(off, setting{name: "hook." + name + ".enabled", value: "false"})
	}
	return off
}

func (p Program) namesIn(ctx context.Context, folder, section string) ([]string, error) {
	output, err := p.read(ctx, call{folder: folder, arguments: []string{"config", "--null", "--name-only", "--get-regexp", `^` + section + `\.`}})
	var failed *failure
	if err != nil && (!errors.As(err, &failed) || failed.code != 1) {
		return nil, fmt.Errorf("look for each %s: %w", section, err)
	}
	var names []string
	for _, key := range records(output) {
		if end := strings.LastIndex(key, "."); end > len(section)+1 {
			names = append(names, key[len(section)+1:end])
		}
	}
	return distinct(names), nil
}

func (p Program) AddWorktree(ctx context.Context, directory, base string, wanted Worktree) (Worktree, error) {
	place, err := p.Locate(ctx, wanted.Folder)
	if err != nil {
		return Worktree{}, err
	}
	commit, err := p.commitOf(ctx, place.Folder, base)
	if err != nil {
		return Worktree{}, err
	}
	return p.addWorktreeAt(ctx, directory, place, commit, wanted)
}

func (p Program) addWorktreeAt(ctx context.Context, directory string, place Place, commit string, wanted Worktree) (Worktree, error) {
	made := Worktree{Folder: filepath.Join(wanted.Path, filepath.FromSlash(place.prefix)), Path: wanted.Path, Repository: place.Top, Branch: wanted.Branch}
	if err := p.write(ctx, place.Top, "worktree", "add", "--no-checkout", "--no-track", "-b", made.Branch, "--", made.Path, commit); err != nil {
		return Worktree{}, fmt.Errorf("make a worktree: %w", err)
	}
	err := p.fill(ctx, directory, made.Path, commit)
	if err == nil {
		if details, missing := os.Stat(made.Folder); missing != nil || !details.IsDir() {
			err = ErrNoSuchFolder
		}
	}
	if err != nil {
		return Worktree{}, errors.Join(err, p.RemoveWorktree(context.WithoutCancel(ctx), made, true))
	}
	return made, nil
}

func (p Program) fill(ctx context.Context, directory, path, commit string) error {
	place, err := p.Locate(ctx, path)
	if err != nil {
		return err
	}
	inside, err := p.prepare(place, directory)
	if err != nil {
		return err
	}
	if _, err := inside.run(ctx, nil, "read-tree", commit); err != nil {
		return fmt.Errorf("read the files of a branch: %w", err)
	}
	if _, err := inside.run(ctx, nil, "checkout-index", "--all", "--index", "--quiet"); err != nil {
		return fmt.Errorf("write the files of a branch: %w", err)
	}
	arriving := filepath.Join(filepath.Dir(place.index), arrivingIndex)
	if err := copyIndex(inside.indexPath(), arriving); err != nil {
		return err
	}
	if err := os.Rename(arriving, place.index); err != nil {
		return fmt.Errorf("give a worktree its index: %w", err)
	}
	return nil
}

func (p Program) LookAtWorktree(ctx context.Context, directory string, worktree Worktree) (Left, error) {
	unique, err := p.countLoose(ctx, worktree.Repository, localBranches+worktree.Branch, "--exclude="+worktree.Branch)
	if err != nil {
		return Left{}, err
	}
	if _, err := os.Lstat(worktree.Path); errors.Is(err, fs.ErrNotExist) {
		return Left{Commits: unique}, nil
	}
	place, err := p.Locate(ctx, worktree.Path)
	if err != nil {
		return Left{}, err
	}
	commit, err := p.headOf(ctx, worktree.Path)
	if err != nil {
		return Left{}, err
	}
	loose, err := p.countLoose(ctx, worktree.Path, commit)
	if err != nil {
		return Left{}, err
	}
	inside, err := p.prepare(place, directory)
	if err != nil {
		return Left{}, err
	}
	files, err := inside.countChanged(ctx, place, commit)
	if err != nil {
		return Left{}, err
	}
	ignored, err := inside.ignored(ctx)
	if err != nil {
		return Left{}, err
	}
	builds, err := inside.unknownTo(ctx, commit, ignored.builds)
	if err != nil {
		return Left{}, err
	}
	return Left{Files: files, Commits: unique, Loose: loose, Ignored: ignored.names, IgnoredCount: ignored.count, Builds: builds}, nil
}

func (p Program) headOf(ctx context.Context, folder string) (string, error) {
	head, err := p.read(ctx, call{folder: folder, arguments: []string{"rev-parse", "--verify", "--quiet", "HEAD^{commit}"}})
	if err != nil {
		return "", fmt.Errorf("find the commit of a worktree: %w", err)
	}
	return strings.TrimSpace(string(head)), nil
}

func (p Program) countLoose(ctx context.Context, folder, from string, excluding ...string) (int64, error) {
	known, err := p.read(ctx, call{folder: folder, arguments: []string{"rev-parse", "--verify", "--quiet", from + "^{commit}"}})
	var failed *failure
	if errors.As(err, &failed) && failed.code == 1 {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("find a commit: %w", err)
	}
	return p.countCommits(ctx, folder, slices.Concat([]string{strings.TrimSpace(string(known)), "--not"}, excluding, []string{"--branches", "--remotes", "--tags"})...)
}

func (p private) changedFiles(ctx context.Context, place Place, commit string) ([]string, error) {
	if err := copyIndex(place.index, p.indexPath()); err != nil {
		return nil, err
	}
	if _, err := p.run(ctx, nil, "update-index", "-q", "--refresh", "--ignore-submodules"); err != nil && !isRefusal(err) {
		return nil, fmt.Errorf("compare a worktree with its index: %w", err)
	}
	different, err := p.run(ctx, nil, "diff-index", "-z", "--name-only", "--no-renames", "--ignore-submodules=dirty", "--no-ext-diff", commit, "--")
	if err != nil {
		return nil, fmt.Errorf("compare a worktree with its commit: %w", err)
	}
	others, err := p.run(ctx, nil, "ls-files", "-z", "--others", "--exclude-standard")
	if err != nil {
		return nil, fmt.Errorf("look for new files: %w", err)
	}
	return distinct(slices.Concat(records(different), records(others))), nil
}

func (p private) countChanged(ctx context.Context, place Place, commit string) (int64, error) {
	changed, err := p.changedFiles(ctx, place, commit)
	if err != nil {
		return 0, err
	}
	staged, err := p.run(ctx, nil, "ls-files", "-z", "--stage")
	if err != nil {
		return 0, fmt.Errorf("look for submodules: %w", err)
	}
	for _, record := range records(staged) {
		_, module, _ := strings.Cut(record, "\t")
		if !strings.HasPrefix(record, moduleMode) {
			continue
		}
		if content, err := os.ReadDir(filepath.Join(place.Top, filepath.FromSlash(module))); err == nil && len(content) > 0 {
			changed = append(changed, module)
		}
	}
	return int64(len(distinct(changed))), nil
}

func (p Program) RemoveWorktree(ctx context.Context, worktree Worktree, withBranch bool) error {
	if err := p.write(ctx, worktree.Repository, "worktree", "remove", "--force", "--", worktree.Path); err != nil {
		return fmt.Errorf("remove a worktree: %w", err)
	}
	if !withBranch {
		return nil
	}
	if err := p.write(ctx, worktree.Repository, "branch", "-D", "--", worktree.Branch); err != nil {
		return fmt.Errorf("remove the branch of a worktree: %w", err)
	}
	return nil
}
