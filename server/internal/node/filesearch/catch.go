package filesearch

import (
	"cmp"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const mostOfAKind = 500

var uninteresting = map[string]bool{
	".git": true, ".worktrees": true, "node_modules": true, "__pycache__": true,
	".cache": true, "caches": true, ".npm": true, "inetcache": true,
	".trash": true, ".trashes": true, "$recycle.bin": true,
}

type catch struct {
	wanted wish
	home   string
	asks   []string
	seen   map[string]bool
	near   [other][2][]string
	cut    bool
}

func newCatch(wanted wish, home string, asks []string) *catch {
	return &catch{wanted: wanted, home: home + string(filepath.Separator), asks: asks, seen: map[string]bool{}}
}

func (c *catch) take(path string) {
	near := c.wanted.nearnessOf(filepath.Base(path))
	if near == other || c.seen[path] || !filepath.IsAbs(path) || isUninteresting(path) {
		return
	}
	place := 1
	if strings.HasPrefix(path, c.home) {
		place = 0
	}
	kept := &c.near[near][place]
	if len(*kept) >= mostOfAKind {
		c.cut = true
		return
	}
	c.seen[path] = true
	*kept = append(*kept, path)
}

func (c *catch) isEmpty() bool {
	return len(c.seen) == 0
}

func isUninteresting(path string) bool {
	parts := strings.FieldsFunc(strings.ToLower(path), func(letter rune) bool { return letter == '/' || letter == filepath.Separator })
	for index, part := range parts {
		if uninteresting[part] || part == "trash" && index > 0 && parts[index-1] == "share" || part == "temp" && index > 1 && parts[index-1] == "local" && parts[index-2] == "appdata" {
			return true
		}
	}
	return false
}

func (c *catch) files(ctx context.Context) (files []nodelink.FoundFile, complete bool) {
	complete = !c.cut
	files = []nodelink.FoundFile{}
	for _, places := range c.near {
		var alike []nodelink.FoundFile
		for _, path := range slices.Concat(places[0], places[1]) {
			if ctx.Err() != nil {
				complete = false
				break
			}
			if found, isThere := c.look(path); isThere {
				alike = append(alike, found)
			}
		}
		slices.SortFunc(alike, func(left, right nodelink.FoundFile) int {
			return cmp.Or(right.ChangedAt.Compare(left.ChangedAt), strings.Compare(left.Path, right.Path))
		})
		files = append(files, alike...)
	}
	if len(files) > nodelink.MostFoundFiles {
		return files[:nodelink.MostFoundFiles], false
	}
	return files, complete
}

func (c *catch) look(path string) (nodelink.FoundFile, bool) {
	found := nodelink.FoundFile{Path: path, Name: filepath.Base(path), Folder: filepath.Dir(path)}
	if slices.ContainsFunc(c.asks, func(folder string) bool { return strings.HasPrefix(path, folder+string(filepath.Separator)) }) {
		return found, true
	}
	details, err := os.Lstat(path)
	if err != nil {
		return found, !errors.Is(err, fs.ErrNotExist)
	}
	found.IsFolder, found.ChangedAt = details.IsDir(), details.ModTime().UTC()
	if details.Mode().IsRegular() {
		found.SizeBytes = details.Size()
	}
	return found, true
}
