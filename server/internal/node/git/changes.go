package git

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type Kind int

const (
	Changed Kind = iota
	Created
	Deleted
	Moved
)

const (
	newEntriesLimit = 20_000
	moveLimit       = "-l400"
	uncounted       = "-"
)

var ErrPath = errors.New("the path is not inside the folder")

type File struct {
	Kind    Kind
	Path    string
	From    string
	Added   int64
	Removed int64
	Binary  bool
	Large   bool
	Now     Mark
	Content string
}

type Changes struct {
	Files   []File
	Nested  []string
	LeftOut int64
}

func (p Program) Changes(ctx context.Context, directory string, baseline Baseline) (Changes, error) {
	view, err := p.view(directory, baseline)
	if err != nil {
		return Changes{}, err
	}
	defer view.leave()
	created, nested, large, err := view.created(ctx, baseline)
	if err != nil {
		return Changes{}, err
	}
	if err := view.addEmpty(ctx, baseline, created); err != nil {
		return Changes{}, err
	}
	if _, err := view.run(ctx, nil, "update-index", "-q", "--refresh", "--ignore-submodules"); err != nil && !isRefusal(err) {
		return Changes{}, fmt.Errorf("compare a folder with its index: %w", err)
	}
	output, err := view.run(ctx, nil, "diff-index", "-z", "--raw", "--numstat", "-M", moveLimit,
		"--ignore-submodules=dirty", "--no-ext-diff", "--no-textconv", "--no-color", "--relative", baseline.Tree, "--", ".")
	if err != nil {
		return Changes{}, fmt.Errorf("compare a folder with its beginning: %w", err)
	}
	files, err := parseChanges(records(output))
	if err != nil {
		return Changes{}, err
	}
	found := Changes{Nested: nested}
	for _, file := range slices.Concat(files, large) {
		if view.complete(&file, baseline) {
			found.Files = append(found.Files, file)
		}
	}
	found.Files = append(found.Files, view.goneLarge(baseline, found.Files)...)
	slices.SortFunc(found.Files, func(one, other File) int { return strings.Compare(one.Path, other.Path) })
	return found, nil
}

func (p private) goneLarge(baseline Baseline, listed []File) []File {
	var gone []File
	for path := range baseline.Large {
		_, err := os.Lstat(filepath.Join(p.folder, filepath.FromSlash(path)))
		if !errors.Is(err, fs.ErrNotExist) || slices.ContainsFunc(listed, func(file File) bool { return file.Path == path }) {
			continue
		}
		gone = append(gone, File{Kind: Deleted, Path: path, Large: true})
	}
	return gone
}

func isRefusal(err error) bool {
	var failed *failure
	return errors.As(err, &failed) && failed.code == 1
}

func (p Program) view(directory string, baseline Baseline) (private, error) {
	inside := p.inPrivate(directory, baseline.Folder, baseline.Top)
	view := inside.viewing()
	view.leave()
	if err := copyIndex(inside.indexPath(), view.indexPath()); err != nil {
		return private{}, err
	}
	return view, nil
}

func (p private) leave() {
	_ = errors.Join(dropIndex(p.indexPath()), dropIndex(p.indexPath()+lockEnding))
}

func (p private) created(ctx context.Context, baseline Baseline, only ...string) (created, nested []string, large []File, err error) {
	arguments := []string{"ls-files", "-z", "--others", "--exclude-standard"}
	if len(only) > 0 {
		arguments = append(append(arguments, "--"), only...)
	}
	output, err := p.run(ctx, nil, arguments...)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("look for new files: %w", err)
	}
	for _, path := range records(output) {
		if folder, isFolder := strings.CutSuffix(path, folderMark); isFolder {
			nested = append(nested, folder)
			continue
		}
		details, err := os.Lstat(filepath.Join(p.folder, filepath.FromSlash(path)))
		if err != nil {
			continue
		}
		_, wasLarge := baseline.Large[path]
		if wasLarge || details.Size() > FileLimit || len(created) >= newEntriesLimit {
			large = append(large, File{Kind: Created, Path: path, Large: true})
			continue
		}
		created = append(created, path)
	}
	return created, nested, large, nil
}

func (p private) addEmpty(ctx context.Context, baseline Baseline, created []string) error {
	if len(created) == 0 {
		return nil
	}
	empty := emptyBlob
	if baseline.Format == longerFormat {
		empty = emptyLongerBlob
	}
	entries := make([]string, 0, len(created))
	for _, path := range created {
		entries = append(entries, "100644 "+empty+" 0\t"+baseline.Prefix+path)
	}
	if _, err := p.run(ctx, joined(entries), "update-index", "-z", "--add", "--replace", "--index-info"); err != nil {
		return fmt.Errorf("note new files: %w", err)
	}
	return nil
}

func (p private) complete(file *File, baseline Baseline) bool {
	details, err := os.Lstat(filepath.Join(p.folder, filepath.FromSlash(file.Path)))
	if err == nil {
		file.Now = markOf(details)
	}
	before, wasLarge := baseline.Large[file.Path]
	switch {
	case err == nil && wasLarge && before.isSame(file.Now):
		return false
	case wasLarge:
		file.Added, file.Removed, file.Large = 0, 0, true
		if file.Kind == Created {
			file.Kind = Changed
		}
	case err == nil && details.Mode().IsRegular() && details.Size() > FileLimit:
		file.Added, file.Removed, file.Large = 0, 0, true
	}
	return true
}

func parseChanges(fields []string) ([]File, error) {
	var files []File
	places := map[string]int{}
	next := 0
	take := func() string {
		if next >= len(fields) {
			next++
			return ""
		}
		next++
		return fields[next-1]
	}
	for next < len(fields) {
		record := take()
		if details, isRaw := strings.CutPrefix(record, ":"); isRaw {
			parts := strings.Fields(details)
			if len(parts) != 5 {
				return nil, errors.New("git listed changes in an unknown way")
			}
			file := File{Path: take(), Kind: kindOf(parts[4]), Content: parts[3]}
			if file.Kind == Moved {
				file.From, file.Path = file.Path, take()
			}
			places[file.Path] = len(files)
			files = append(files, file)
			continue
		}
		counts := strings.SplitN(record, "\t", 3)
		if len(counts) != 3 {
			return nil, errors.New("git counted lines in an unknown way")
		}
		path := counts[2]
		if path == "" {
			take()
			path = take()
		}
		index, known := places[path]
		if !known {
			continue
		}
		files[index].Binary = counts[0] == uncounted
		files[index].Added, _ = strconv.ParseInt(counts[0], 10, 64)
		files[index].Removed, _ = strconv.ParseInt(counts[1], 10, 64)
	}
	if next > len(fields) {
		return nil, errors.New("git ended its list too early")
	}
	return files, nil
}

func kindOf(status string) Kind {
	switch status[0] {
	case 'A':
		return Created
	case 'D':
		return Deleted
	case 'R':
		return Moved
	default:
		return Changed
	}
}

func (p Program) Diff(ctx context.Context, directory string, baseline Baseline, path, from string) ([]string, error) {
	paths, err := pathsOf(path, from)
	if err != nil {
		return nil, err
	}
	for _, asked := range paths {
		details, err := os.Lstat(filepath.Join(baseline.Folder, filepath.FromSlash(asked)))
		_, wasLarge := baseline.Large[asked]
		if wasLarge || (err == nil && (details.IsDir() || details.Size() > FileLimit)) {
			return nil, nil
		}
	}
	view, err := p.view(directory, baseline)
	if err != nil {
		return nil, err
	}
	defer view.leave()
	created, _, _, err := view.created(ctx, baseline, paths...)
	if err != nil {
		return nil, err
	}
	if err := view.addEmpty(ctx, baseline, created); err != nil {
		return nil, err
	}
	arguments := []string{"diff-index", "-p", "-U3", "-M", "--ignore-submodules=dirty", "--no-ext-diff", "--no-textconv", "--no-color", "--relative", baseline.Tree, "--"}
	output, err := view.run(ctx, nil, append(arguments, paths...)...)
	if err != nil {
		return nil, fmt.Errorf("compare a file with its beginning: %w", err)
	}
	return hunks(string(output)), nil
}

func pathsOf(path, from string) ([]string, error) {
	paths := []string{path}
	if from != "" {
		paths = append(paths, from)
	}
	for _, asked := range paths {
		if asked == "." || strings.ContainsRune(asked, 0) || !filepath.IsLocal(filepath.FromSlash(asked)) {
			return nil, ErrPath
		}
	}
	return paths, nil
}

func hunks(patch string) []string {
	var lines []string
	inside := false
	for line := range strings.Lines(patch) {
		line = strings.TrimSuffix(line, "\n")
		switch {
		case strings.HasPrefix(line, "diff --git "):
			inside = false
		case strings.HasPrefix(line, "@@ "):
			inside = true
		}
		if inside {
			lines = append(lines, line)
		}
	}
	return lines
}
