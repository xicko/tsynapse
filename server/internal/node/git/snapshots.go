package git

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	snapshotsName = "snapshots"
	lockEnding    = ".lock"
	nestedLimit   = 50
)

type Snapshot struct {
	Tree   string          `json:"tree"`
	Commit string          `json:"commit,omitempty"`
	Taken  time.Time       `json:"taken"`
	Large  map[string]Mark `json:"large,omitempty"`
	Nested []string        `json:"nested,omitempty"`
}

func (b Baseline) Snapshot() Snapshot {
	return Snapshot{Tree: b.Tree, Commit: b.Commit, Taken: b.Taken, Large: b.Large}
}

func (p Program) following(directory string, baseline Baseline) private {
	inside := p.inPrivate(directory, baseline.Folder, baseline.Top)
	inside.index = snapshotsName
	return inside
}

func (p Program) Snapshot(ctx context.Context, directory string, baseline Baseline) (Snapshot, error) {
	following := p.following(directory, baseline)
	if err := dropIndex(following.indexPath() + lockEnding); err != nil {
		return Snapshot{}, err
	}
	if _, err := os.Lstat(following.indexPath()); errors.Is(err, fs.ErrNotExist) {
		if err := following.follow(ctx, filepath.Join(directory, indexName)); err != nil {
			return Snapshot{}, errors.Join(err, dropIndex(following.indexPath()))
		}
	}
	left, err := following.store(ctx)
	if err != nil {
		return Snapshot{}, err
	}
	tree, err := following.writeTree(ctx)
	if err != nil {
		return Snapshot{}, err
	}
	commit, err := p.commitIn(ctx, baseline.Folder)
	if err != nil {
		return Snapshot{}, err
	}
	return Snapshot{
		Tree: tree, Commit: commit, Taken: time.Now().UTC(), Large: left.large, Nested: left.nested[:min(len(left.nested), nestedLimit)],
	}, nil
}

func (p Program) commitIn(ctx context.Context, folder string) (string, error) {
	commit, err := p.answers(ctx, folder, "rev-parse", "--verify", "--quiet", "HEAD^{commit}")
	if err != nil {
		return "", fmt.Errorf("find the commit of a folder: %w", err)
	}
	return commit, nil
}

func (p private) follow(ctx context.Context, beginning string) error {
	if err := copyIndex(beginning, p.indexPath()); err != nil {
		return err
	}
	if _, err := p.run(ctx, nil, "update-index", "-q", "--refresh", "--ignore-submodules"); err != nil && !isRefusal(err) {
		return fmt.Errorf("compare a folder with its index: %w", err)
	}
	return nil
}

func (p Program) Between(ctx context.Context, directory string, baseline Baseline, from, to Snapshot) (Changes, error) {
	var files []File
	if from.Tree != to.Tree {
		output, err := p.following(directory, baseline).run(ctx, nil, "diff-tree", "-r", "-z", "--raw", "--numstat", "-M", moveLimit,
			"--no-ext-diff", "--no-textconv", "--no-color", "--relative", from.Tree, to.Tree, "--", ".")
		if err != nil {
			return Changes{}, fmt.Errorf("compare two states of a folder: %w", err)
		}
		files, err = parseChanges(records(output))
		if err != nil {
			return Changes{}, err
		}
	}
	files = withLarge(files, from.Large, to.Large)
	slices.SortFunc(files, func(one, other File) int { return strings.Compare(one.Path, other.Path) })
	return Changes{Files: files, Nested: to.Nested}, nil
}

func withLarge(files []File, before, after map[string]Mark) []File {
	either := maps.Clone(before)
	if either == nil {
		either = map[string]Mark{}
	}
	maps.Copy(either, after)
	files = withoutMoves(files, either)
	listed := make(map[string]int, len(files))
	for index, file := range files {
		listed[file.Path] = index
	}
	for path := range either {
		was, wasLarge := before[path]
		is, isLarge := after[path]
		if wasLarge && isLarge && was.isSame(is) {
			continue
		}
		index, isListed := listed[path]
		if !isListed {
			index = len(files)
			files = append(files, File{Path: path, Kind: kindOfLarge(was, wasLarge, is, isLarge)})
		}
		file := &files[index]
		if (file.Kind == Created && wasLarge) || (file.Kind == Deleted && isLarge) {
			file.Kind = Changed
		}
		file.Added, file.Removed, file.Large, file.Now = 0, 0, true, is
	}
	return files
}

func withoutMoves(files []File, large map[string]Mark) []File {
	for index := range files {
		file := &files[index]
		_, isLarge := large[file.Path]
		_, wasLarge := large[file.From]
		if file.Kind != Moved || !isLarge && !wasLarge {
			continue
		}
		files = append(files, File{Path: file.From, Kind: Deleted})
		files[index] = File{Path: file.Path, Kind: Created, Content: file.Content}
	}
	return files
}

func kindOfLarge(was Mark, wasLarge bool, is Mark, isLarge bool) Kind {
	switch {
	case !wasLarge && !is.Known:
		return Created
	case !isLarge && !was.Known:
		return Deleted
	default:
		return Changed
	}
}

func (p Program) DiffBetween(ctx context.Context, directory string, baseline Baseline, from, to Snapshot, path, movedFrom string) ([]string, error) {
	paths, err := pathsOf(path, movedFrom)
	if err != nil {
		return nil, err
	}
	for _, asked := range paths {
		_, wasLarge := from.Large[asked]
		_, isLarge := to.Large[asked]
		if wasLarge || isLarge {
			return nil, nil
		}
	}
	arguments := []string{"diff-tree", "-r", "-p", "-U3", "-M", "--no-ext-diff", "--no-textconv", "--no-color", "--relative", from.Tree, to.Tree, "--"}
	output, err := p.following(directory, baseline).run(ctx, nil, append(arguments, paths...)...)
	if err != nil {
		return nil, fmt.Errorf("compare two states of a file: %w", err)
	}
	return hunks(string(output)), nil
}

func (p Program) Prune(ctx context.Context, directory string, baseline Baseline, kept []string) error {
	if _, err := p.following(directory, baseline).run(ctx, nil, append([]string{"prune", "--expire=now", baseline.Tree}, kept...)...); err != nil {
		return fmt.Errorf("remove old states of a folder: %w", err)
	}
	return nil
}

func Stored(directory string) (int64, error) {
	stored := int64(0)
	err := fs.WalkDir(os.DirFS(directory), "objects", func(_ string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		details, err := entry.Info()
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err == nil {
			stored += details.Size()
		}
		return err
	})
	if err != nil {
		return 0, fmt.Errorf("measure the states of a folder: %w", err)
	}
	return stored, nil
}
