package explorer

import (
	"cmp"
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/adrg/xdg"

	"github.com/xicko/tsynapse/server/internal/diskspace"
	"github.com/xicko/tsynapse/server/internal/node/repositories"
	"github.com/xicko/tsynapse/server/internal/node/trash"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	kindHome   = "home"
	kindDisk   = "disk"
	kindSystem = "system"
	systemRoot = "/"
	diskPrefix = kindDisk + ":"

	stateReady      = "ready"
	stateNeedsRight = "needs_right"

	spacePatience = 2 * time.Second
)

var abilities = []string{"links", "thumbnails", "trash", "write", "zip"}

type place struct {
	id   string
	kind string
	name string
	root string
}

type computer struct {
	home    string
	usual   func() []place
	mounts  func(ctx context.Context) []string
	guarded func() []string
	own     string
	kept    []string
	facts   facts
	throw   func(ctx context.Context, paths []string, check func(path string) error, tell func(path string, thrown trash.Thrown, err error))
}

func thisComputer(own string) (computer, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return computer{}, err
	}
	return computer{home: home, usual: usualFolders, mounts: mounts, guarded: repositories.Protected, own: own, kept: keptFolders(home, own), facts: facts{stat: os.Stat, lstat: os.Lstat}, throw: trash.Put}, nil
}

func usualFolders() []place {
	known := xdg.UserDirs
	return []place{
		{id: "desktop", kind: "desktop", root: known.Desktop},
		{id: "documents", kind: "documents", root: known.Documents},
		{id: "downloads", kind: "downloads", root: known.Download},
		{id: "pictures", kind: "pictures", root: known.Pictures},
		{id: "music", kind: "music", root: known.Music},
		{id: "videos", kind: "videos", root: known.Videos},
	}
}

func (c computer) isUsual(one place) bool {
	return one.root != "" && filepath.Clean(one.root) != filepath.Clean(c.home)
}

func diskAt(folder string) place {
	name := strings.TrimRight(filepath.Base(folder), `\/`)
	return place{id: diskPrefix + folder, kind: kindDisk, name: cmp.Or(name, filepath.VolumeName(folder)), root: folder}
}

func (c computer) places(ctx context.Context) []place {
	all := []place{{id: kindHome, kind: kindHome, root: c.home}}
	for _, one := range c.usual() {
		if c.isUsual(one) {
			all = append(all, one)
		}
	}
	disks := c.mounts(ctx)
	slices.Sort(disks)
	for _, folder := range slices.Compact(disks) {
		all = append(all, diskAt(folder))
	}
	if runtime.GOOS != "windows" {
		all = append(all, place{id: kindSystem, kind: kindSystem, root: systemRoot})
	}
	return all
}

func (c computer) isFolder(path string) bool {
	entry, err := c.facts.stat(path)
	return err == nil && entry.IsDir()
}

func (c computer) find(ctx context.Context, id string) (place, error) {
	folder, isDisk := strings.CutPrefix(id, diskPrefix)
	switch {
	case isServer(id):
		return place{}, errNoSuchWork
	case id == kindHome:
		return place{id: id, kind: kindHome, root: c.home}, nil
	case id == kindSystem && runtime.GOOS != "windows":
		return place{id: id, kind: kindSystem, root: systemRoot}, nil
	case isDisk && slices.Contains(c.mounts(ctx), folder):
		return diskAt(folder), nil
	}
	for _, one := range c.usual() {
		if one.id == id && c.isUsual(one) {
			return one, nil
		}
	}
	return place{}, errGone
}

func (c computer) describe(ctx context.Context) []nodelink.ExplorerPlace {
	all := c.places(ctx)
	guarded := c.guarded()
	shown := make([]nodelink.ExplorerPlace, len(all))
	isMissing := make([]bool, len(all))
	var looked sync.WaitGroup
	for index, one := range all {
		shown[index] = nodelink.ExplorerPlace{ID: one.id, Kind: one.kind, Name: one.name, Folder: one.root, State: stateReady, Can: abilities}
		if repositories.IsProtected(guarded, one.root) {
			shown[index].State, shown[index].Reason = stateNeedsRight, errGuarded.Message
			continue
		}
		at := nodelink.ExplorerSpot{PlaceID: one.id}
		looked.Go(func() {
			if one.kind != kindHome && one.kind != kindDisk && one.kind != kindSystem {
				isFolder, err := through(ctx, at, spacePatience, func() (bool, error) { return c.isFolder(one.root), nil })
				isMissing[index] = err == nil && !isFolder
				return
			}
			space, err := through(ctx, at, spacePatience, func() (diskspace.Space, error) { return diskspace.Measure(one.root) })
			if err == nil && space.Total > 0 {
				shown[index].FreeBytes, shown[index].TotalBytes = &space.Free, &space.Total
			}
		})
	}
	looked.Wait()
	there := make([]nodelink.ExplorerPlace, 0, len(shown))
	for index, one := range shown {
		if !isMissing[index] {
			there = append(there, one)
		}
	}
	return there
}
