package filelist

import (
	"context"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

const (
	mostPaths = 200_000
	mostLooks = 400_000
	mostDepth = 24
	marker    = ".git"
)

var skipped = []string{marker, ".worktrees", "node_modules", ".Trash", "Library"}

type Found struct {
	Paths    []string
	Complete bool
}

type Tracked func(ctx context.Context, directory string) ([]string, error)

type search struct {
	tracked Tracked
	found   Found
	looks   int
}

func Of(ctx context.Context, tracked Tracked, directory string) Found {
	looking := &search{tracked: tracked, found: Found{Complete: true}}
	if isInRepository(directory) && looking.listWithGit(ctx, directory, "") && (len(looking.found.Paths) > 0 || isRepository(directory)) {
		return looking.found
	}
	looking.walk(ctx, directory)
	return looking.found
}

func isInRepository(directory string) bool {
	for folder := directory; ; folder = filepath.Dir(folder) {
		if isRepository(folder) {
			return true
		}
		if folder == filepath.Dir(folder) {
			return false
		}
	}
}

func isRepository(folder string) bool {
	_, err := os.Lstat(filepath.Join(folder, marker))
	return err == nil
}

func (s *search) add(file string) bool {
	if last := len(s.found.Paths) - 1; last >= 0 && s.found.Paths[last] == file {
		return true
	}
	if len(s.found.Paths) >= mostPaths {
		s.found.Complete = false
		return false
	}
	s.found.Paths = append(s.found.Paths, file)
	return true
}

func (s *search) listWithGit(ctx context.Context, directory, prefix string) bool {
	if s.tracked == nil {
		return false
	}
	files, err := s.tracked(ctx, directory)
	if err != nil {
		return false
	}
	for _, file := range files {
		if !strings.HasSuffix(file, "/") && !s.add(path.Join(prefix, file)) {
			break
		}
	}
	return true
}

func (s *search) walk(ctx context.Context, directory string) {
	folder, err := os.OpenRoot(directory)
	if err != nil {
		s.found.Complete = false
		return
	}
	defer func() { _ = folder.Close() }()
	_ = fs.WalkDir(folder.FS(), ".", func(place string, entry fs.DirEntry, err error) error {
		s.looks++
		if ctx.Err() != nil || s.looks > mostLooks {
			s.found.Complete = false
			return fs.SkipAll
		}
		if err != nil {
			s.found.Complete = false
			if entry != nil && entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if !entry.IsDir() {
			if (entry.Type().IsRegular() || entry.Type()&fs.ModeSymlink != 0) && !s.add(place) {
				return fs.SkipAll
			}
			return nil
		}
		return s.enter(ctx, directory, place, entry.Name())
	})
}

func (s *search) enter(ctx context.Context, directory, place, name string) error {
	if place == "." {
		return nil
	}
	if slices.Contains(skipped, name) || strings.Count(place, "/") >= mostDepth {
		return fs.SkipDir
	}
	inside := filepath.Join(directory, filepath.FromSlash(place))
	if isRepository(inside) && s.listWithGit(ctx, inside, place) {
		return fs.SkipDir
	}
	return nil
}
