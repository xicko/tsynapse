package explorer

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/node/archives"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const choosePatience = 5 * time.Second

type chosen struct {
	nodelink.ExplorerSpot

	Made      time.Time `json:"made,omitzero"`
	IsMissing bool      `json:"isMissing,omitempty"`
	As        string    `json:"as,omitempty"`
}

func (c computer) choose(ctx context.Context, spots []nodelink.ExplorerSpot) []chosen {
	began := time.Now()
	folders := map[string]string{}
	items := make([]chosen, len(spots))
	for index, spot := range spots {
		items[index].ExplorerSpot = spot
		if ctx.Err() != nil || clock.Since(began) > choosePatience {
			continue
		}
		at, full, err := c.locate(ctx, spot)
		if err != nil {
			continue
		}
		if archive, isIn := archiveAbove(at.root, full); isIn {
			items[index].Made = bornAt(archive)
			continue
		}
		folder, isKnown := folders[filepath.Dir(full)]
		if !isKnown {
			if folder, err = c.follow(at, filepath.Dir(full)); err != nil {
				continue
			}
			folders[filepath.Dir(full)] = folder
		}
		real := filepath.Join(folder, filepath.Base(full))
		details, err := os.Lstat(real)
		if err == nil {
			items[index].Made = madeAt(real, details)
		}
		items[index].IsMissing = errors.Is(err, fs.ErrNotExist)
	}
	return items
}

func archiveAbove(root, full string) (string, bool) {
	inside, err := filepath.Rel(root, full)
	if err != nil {
		return "", false
	}
	parts := strings.Split(inside, string(filepath.Separator))
	for index := range len(parts) - 1 {
		if archives.KindOf(parts[index]) == archives.None {
			continue
		}
		at, err := filepath.EvalSymlinks(filepath.Join(root, filepath.Join(parts[:index+1]...)))
		if err != nil {
			return "", false
		}
		if details, err := os.Lstat(at); err == nil && details.Mode().IsRegular() {
			return at, true
		}
	}
	return "", false
}

func bornAt(path string) time.Time {
	details, err := os.Lstat(path)
	if err != nil {
		return time.Time{}
	}
	return madeAt(path, details)
}

func (c chosen) isAnother(made time.Time) bool {
	return c.IsMissing || !c.Made.IsZero() && !made.IsZero() && !made.Equal(c.Made)
}
