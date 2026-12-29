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

var abilities = []string{"links", "thumbnails"}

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
}

func thisComputer(own string) (computer, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return computer{}, err
	}
	return computer{home: home, usual: usualFolders, mounts: mounts, guarded: repositories.Protected, own: own}, nil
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

func (c computer) places(ctx context.Context) []place {
	all := []place{{id: kindHome, kind: kindHome, root: c.home}}
	for _, one := range c.usual() {
		if one.root != "" && filepath.Clean(one.root) != filepath.Clean(c.home) && isFolder(one.root) {
			all = append(all, one)
		}
	}
	disks := c.mounts(ctx)
	slices.Sort(disks)
	for _, folder := range slices.Compact(disks) {
		name := strings.TrimRight(filepath.Base(folder), `\/`)
		all = append(all, place{id: diskPrefix + folder, kind: kindDisk, name: cmp.Or(name, filepath.VolumeName(folder)), root: folder})
	}
	if runtime.GOOS != "windows" {
		all = append(all, place{id: kindSystem, kind: kindSystem, root: systemRoot})
	}
	return all
}

func isFolder(path string) bool {
	entry, err := os.Stat(path)
	return err == nil && entry.IsDir()
}

func (c computer) find(ctx context.Context, id string) (place, error) {
	for _, one := range c.places(ctx) {
		if one.id == id {
			return one, nil
		}
	}
	return place{}, errGone
}

func (c computer) describe(ctx context.Context) []nodelink.ExplorerPlace {
	all := c.places(ctx)
	guarded := c.guarded()
	shown := make([]nodelink.ExplorerPlace, len(all))
	var measured sync.WaitGroup
	for index, one := range all {
		shown[index] = nodelink.ExplorerPlace{ID: one.id, Kind: one.kind, Name: one.name, Folder: one.root, State: stateReady, Can: abilities}
		if repositories.IsProtected(guarded, one.root) {
			shown[index].State, shown[index].Reason = stateNeedsRight, errGuarded.Message
			continue
		}
		if one.kind != kindHome && one.kind != kindDisk && one.kind != kindSystem {
			continue
		}
		measured.Go(func() {
			space, err := through(ctx, one.id, spacePatience, func() (diskspace.Space, error) { return diskspace.Measure(one.root) })
			if err == nil && space.Total > 0 {
				shown[index].FreeBytes, shown[index].TotalBytes = &space.Free, &space.Total
			}
		})
	}
	measured.Wait()
	return shown
}
