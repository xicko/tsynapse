package leftovers

import (
	"context"
	"io/fs"
	"path/filepath"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/occupied"
)

const repositoryFolder = ".git"

type Load struct {
	Folder string
	Builds []string
}

type Weight struct {
	Bytes     int64
	ChangedAt time.Time
	Holds     bool
	Builds    map[string]Weight
}

type scale struct {
	Weight

	device uint64
	shared map[occupied.Inode]uint64
}

func newScale() *scale {
	return &scale{shared: map[occupied.Inode]uint64{}}
}

type weighing struct {
	whole  *scale
	builds map[string]*scale
	inside string
}

func weigh(ctx context.Context, load Load) (Weight, error) {
	on := weighing{whole: newScale(), builds: map[string]*scale{}}
	for _, build := range load.Builds {
		on.builds[filepath.Join(load.Folder, filepath.FromSlash(build))] = newScale()
	}
	err := filepath.WalkDir(load.Folder, func(path string, entry fs.DirEntry, err error) error {
		on.put(path, entry, err)
		return ctx.Err()
	})
	weight := on.whole.Weight
	if len(load.Builds) > 0 {
		weight.Builds = map[string]Weight{}
	}
	for _, build := range load.Builds {
		weight.Builds[build] = on.builds[filepath.Join(load.Folder, filepath.FromSlash(build))].Weight
	}
	return weight, err
}

func (w *weighing) put(path string, entry fs.DirEntry, err error) {
	if _, begins := w.builds[path]; begins {
		w.inside = path
	} else if w.inside != "" && !strings.HasPrefix(path, w.inside+string(filepath.Separator)) {
		w.inside = ""
	}
	scales := []*scale{w.whole}
	if build := w.builds[w.inside]; build != nil {
		build.Holds = build.Holds || entry != nil && entry.Name() == repositoryFolder
		scales = append(scales, build)
	}
	var details fs.FileInfo
	if err == nil {
		details, err = entry.Info()
	}
	for _, scale := range scales {
		if err != nil {
			scale.Holds = true
			continue
		}
		scale.put(details)
	}
}

func (s *scale) put(details fs.FileInfo) {
	bytes, place, names := occupied.By(details)
	if s.ChangedAt.IsZero() {
		s.device = place.Device
	}
	s.Holds = s.Holds || !mayRemove(details) || place.Device != s.device
	if changedAt := details.ModTime(); changedAt.After(s.ChangedAt) {
		s.ChangedAt = changedAt
	}
	if names > 1 && !details.IsDir() {
		s.shared[place]++
		if s.shared[place] < names {
			return
		}
		delete(s.shared, place)
	}
	s.Bytes += bytes
}
