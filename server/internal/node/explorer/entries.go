package explorer

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/archives"
	"github.com/xicko/tsynapse/server/internal/node/slowdisk"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	readAtOnce = 1000
	anyWrite   = 0o222

	entryPatience = time.Second
	mostSlow      = 2
)

type facts struct {
	stat  func(path string) (fs.FileInfo, error)
	lstat func(path string) (fs.FileInfo, error)
}

type glance struct {
	facts

	ctx  context.Context
	slow map[string]int
}

func (c computer) glance(ctx context.Context) glance {
	return glance{facts: c.facts, ctx: ctx, slow: map[string]int{}}
}

func (c computer) read(ctx context.Context, folder string) ([]nodelink.ExplorerEntry, error) {
	root, err := os.OpenRoot(folder)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	opened, err := root.Open(".")
	if err != nil {
		return nil, err
	}
	defer func() { _ = opened.Close() }()
	own, _ := os.Stat(c.own)
	look := c.glance(ctx)
	entries := []nodelink.ExplorerEntry{}
	for {
		found, err := opened.ReadDir(readAtOnce)
		for _, one := range found {
			if isOurs(one.Name()) {
				continue
			}
			details, err := look.at(folder, one)
			switch {
			case nodelink.HasCode(err, nodelink.CodeUnavailable):
				entries = append(entries, onlyName(one))
			case err == nil && (own == nil || !os.SameFile(details, own)):
				entries = append(entries, look.entry(folder, details))
			}
		}
		switch {
		case len(entries) > mostInFolder:
			return nil, errTooMany
		case errors.Is(err, io.EOF):
			return entries, nil
		case err != nil:
			return nil, err
		}
	}
}

func (g glance) at(folder string, one fs.DirEntry) (fs.FileInfo, error) {
	if !one.IsDir() {
		return one.Info()
	}
	path := filepath.Join(folder, one.Name())
	return g.soon("inside "+path, func() (fs.FileInfo, error) { return g.lstat(path) })
}

func (g glance) soon(place string, ask func() (fs.FileInfo, error)) (fs.FileInfo, error) {
	ctx, cancel := context.WithTimeout(g.ctx, entryPatience)
	defer cancel()
	return slowdisk.Ask(ctx, string(nodelink.CapabilityExplorer)+" "+place, ask)
}

func onlyName(one fs.DirEntry) nodelink.ExplorerEntry {
	return nodelink.ExplorerEntry{Name: nodelink.ShownExplorerName(one.Name()), Kind: kindOf(one.Type()), IsHidden: strings.HasPrefix(one.Name(), ".")}
}

func (g glance) entry(folder string, details fs.FileInfo) nodelink.ExplorerEntry {
	changed := details.ModTime().UTC()
	entry := nodelink.ExplorerEntry{
		Name:       nodelink.ShownExplorerName(details.Name()),
		Kind:       kindOf(details.Mode()),
		ChangedAt:  &changed,
		IsHidden:   strings.HasPrefix(details.Name(), ".") || isMarkedHidden(details),
		IsReadOnly: details.Mode().Type()&fs.ModeSymlink == 0 && details.Mode().Perm()&anyWrite == 0,
	}
	if entry.Kind == kindLink {
		entry.LeadsTo = g.leadsTo(filepath.Join(folder, details.Name()))
	}
	if entry.Kind == kindFile {
		size := details.Size()
		entry.SizeBytes = &size
		entry.HasThumbnail = isDrawable(details.Name(), size)
	}
	entry.IsArchive = isArchive(entry)
	return entry
}

func isArchive(entry nodelink.ExplorerEntry) bool {
	return (entry.Kind == kindFile || entry.LeadsTo == kindFile) && archives.KindOf(entry.Name) != archives.None
}

func (g glance) leadsTo(link string) string {
	target, err := os.Readlink(link)
	if err != nil {
		return toNothing
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(filepath.Dir(link), target)
	}
	place := slowdisk.PlaceOf(target)
	if g.slow[place] >= mostSlow {
		return ""
	}
	details, err := g.soon("link to "+place, func() (fs.FileInfo, error) { return g.stat(link) })
	switch {
	case nodelink.HasCode(err, nodelink.CodeUnavailable):
		g.slow[place]++
		return ""
	case err != nil:
		return toNothing
	case details.IsDir():
		return kindFolder
	case details.Mode().IsRegular():
		return kindFile
	default:
		return toNothing
	}
}

func kindOf(mode fs.FileMode) string {
	switch {
	case mode.IsDir():
		return kindFolder
	case mode.IsRegular():
		return kindFile
	case mode&fs.ModeSymlink != 0:
		return kindLink
	default:
		return kindOther
	}
}
