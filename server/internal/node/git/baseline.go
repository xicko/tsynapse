package git

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	storedLimit = 100 << 20
	folderMark  = "/"
	newMark     = "? "
)

var ErrIgnored = errors.New("the repository ignores the folder")

type Baseline struct {
	Folder string          `json:"folder"`
	Top    string          `json:"top"`
	Prefix string          `json:"prefix"`
	Format string          `json:"format"`
	Tree   string          `json:"tree"`
	Commit string          `json:"commit,omitempty"`
	Taken  time.Time       `json:"taken"`
	Large  map[string]Mark `json:"large,omitempty"`
}

type Mark struct {
	Size    int64 `json:"size"`
	Changed int64 `json:"changed"`
	Known   bool  `json:"known,omitempty"`
}

func markOf(details fs.FileInfo) Mark {
	return Mark{Size: details.Size(), Changed: details.ModTime().UnixNano()}
}

func (m Mark) isSame(other Mark) bool {
	return m.Size == other.Size && m.Changed == other.Changed
}

func (p Program) Begin(ctx context.Context, directory, folder string) (Baseline, error) {
	place, err := p.Locate(ctx, folder)
	if err != nil {
		return Baseline{}, err
	}
	inside, err := p.prepare(place, directory)
	if err != nil {
		return Baseline{}, err
	}
	if err := copyIndex(place.index, inside.indexPath()); err != nil {
		return Baseline{}, err
	}
	if err := inside.checkIndex(ctx); err != nil {
		return Baseline{}, err
	}
	if place.prefix != "" {
		if ignored, err := inside.ignoresFolder(ctx); err != nil || ignored {
			return Baseline{}, errors.Join(err, onlyIf(ignored, ErrIgnored))
		}
	}
	baseline := Baseline{
		Folder: place.Folder, Top: place.Top, Prefix: place.prefix, Format: place.format,
		Taken: time.Now().UTC().Truncate(time.Second),
	}
	left, err := inside.store(ctx)
	if err != nil {
		return Baseline{}, err
	}
	if err := inside.settle(ctx); err != nil {
		return Baseline{}, err
	}
	baseline.Large = left.large
	if baseline.Commit, err = p.commitIn(ctx, place.Folder); err != nil {
		return Baseline{}, err
	}
	baseline.Tree, err = inside.writeTree(ctx)
	return baseline, err
}

func onlyIf(holds bool, err error) error {
	if holds {
		return err
	}
	return nil
}

func (p private) checkIndex(ctx context.Context) error {
	_, err := p.run(ctx, nil, "ls-files", "-z", "--unmerged")
	var failed *failure
	if !errors.As(err, &failed) {
		return err
	}
	if err := dropIndex(p.indexPath()); err != nil {
		return err
	}
	_, err = p.run(ctx, nil, "ls-files", "-z", "--unmerged")
	if errors.As(err, &failed) {
		return errors.Join(ErrUnreadable, err)
	}
	return err
}

func (p private) ignoresFolder(ctx context.Context) (bool, error) {
	_, err := p.runWith(ctx, []string{"GIT_LITERAL_PATHSPECS=0"}, nil, "check-ignore", "-q", "--", ".")
	var failed *failure
	if errors.As(err, &failed) && failed.code == 1 {
		return false, nil
	}
	return err == nil, err
}

type leftOut struct {
	large  map[string]Mark
	nested []string
}

func (p private) store(ctx context.Context) (leftOut, error) {
	output, err := p.run(ctx, nil, "ls-files", "-z", "-t", "--modified", "--deleted", "--others", "--exclude-standard")
	if err != nil {
		return leftOut{}, fmt.Errorf("look for changed files: %w", err)
	}
	left := leftOut{large: map[string]Mark{}}
	var kept, replaced []string
	stored := int64(0)
	for _, record := range distinct(records(output)) {
		path, isNew := strings.CutPrefix(record, newMark)
		if !isNew {
			_, path, _ = strings.Cut(record, " ")
		}
		if folder, isFolder := strings.CutSuffix(path, folderMark); isFolder {
			left.nested = append(left.nested, folder)
			continue
		}
		details, err := os.Lstat(filepath.Join(p.folder, filepath.FromSlash(path)))
		if err == nil && details.Mode().IsRegular() {
			if details.Size() > FileLimit || stored+details.Size() > storedLimit {
				mark := markOf(details)
				mark.Known = !isNew
				left.large[path] = mark
				continue
			}
			stored += details.Size()
		}
		if err == nil && details.IsDir() && !isNew && !p.isRepository(path) {
			replaced = append(replaced, path)
			continue
		}
		kept = append(kept, path)
	}
	if len(replaced) > 0 {
		if _, err := p.run(ctx, joined(distinct(replaced)), "update-index", "-z", "--force-remove", "--stdin"); err != nil {
			return leftOut{}, fmt.Errorf("leave files out that are folders now: %w", err)
		}
	}
	if len(kept) > 0 {
		if _, err := p.run(ctx, joined(distinct(kept)), "update-index", "-z", "--add", "--remove", "--replace", "--stdin"); err != nil {
			return leftOut{}, fmt.Errorf("keep the state of changed files: %w", err)
		}
	}
	return left, nil
}

func (p private) isRepository(path string) bool {
	_, err := os.Lstat(filepath.Join(p.folder, filepath.FromSlash(path), repositoryFolder))
	return err == nil
}

func (p private) writeTree(ctx context.Context) (string, error) {
	tree, err := p.run(ctx, nil, "write-tree", "--missing-ok")
	if err != nil {
		return "", fmt.Errorf("keep the state of a folder: %w", err)
	}
	return strings.TrimSpace(string(tree)), nil
}

func (p private) settle(ctx context.Context) error {
	top := p.fromTop()
	output, err := top.run(ctx, nil, "ls-files", "-z", "--unmerged")
	if err != nil {
		return fmt.Errorf("look for conflicts: %w", err)
	}
	var open []string
	for _, record := range records(output) {
		if _, path, found := strings.Cut(record, "\t"); found {
			open = append(open, path)
		}
	}
	if len(open) == 0 {
		return nil
	}
	if _, err := top.run(ctx, joined(distinct(open)), "update-index", "-z", "--force-remove", "--stdin"); err != nil {
		return fmt.Errorf("leave conflicts out: %w", err)
	}
	return nil
}

func distinct(paths []string) []string {
	seen := make(map[string]bool, len(paths))
	var once []string
	for _, path := range paths {
		if !seen[path] {
			seen[path] = true
			once = append(once, path)
		}
	}
	return once
}
