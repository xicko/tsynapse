package leftovers

import (
	"context"
	"io/fs"
	"path/filepath"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/occupied"
)

type Weight struct {
	Bytes     int64
	ChangedAt time.Time
	Holds     bool
}

type scale struct {
	Weight

	shared map[occupied.Inode]uint64
}

func Weigh(ctx context.Context, folder string) (Weight, error) {
	on := scale{shared: map[occupied.Inode]uint64{}}
	err := filepath.WalkDir(folder, func(_ string, entry fs.DirEntry, err error) error {
		if err == nil {
			on.put(entry)
		} else {
			on.Holds = true
		}
		return ctx.Err()
	})
	return on.Weight, err
}

func (s *scale) put(entry fs.DirEntry) {
	details, err := entry.Info()
	if err != nil {
		s.Holds = true
		return
	}
	s.Holds = s.Holds || !mayRemove(details)
	if changedAt := details.ModTime(); changedAt.After(s.ChangedAt) {
		s.ChangedAt = changedAt
	}
	bytes, place, names := occupied.By(details)
	if names > 1 && !details.IsDir() {
		s.shared[place]++
		if s.shared[place] < names {
			return
		}
		delete(s.shared, place)
	}
	s.Bytes += bytes
}
