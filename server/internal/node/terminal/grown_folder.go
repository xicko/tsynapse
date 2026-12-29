package terminal

import (
	"os"
	"strings"

	"github.com/xicko/tsynapse/server/internal/node/room"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (e *Executor) FollowDisks(disks *room.Watcher) { e.disks.Store(disks) }

func (e *Executor) grownFolder() nodelink.GrownFolder {
	disks := e.disks.Load()
	if disks == nil {
		return nodelink.GrownFolder{}
	}
	found, isKnown := disks.Grown()
	if !isKnown {
		return nodelink.GrownFolder{}
	}
	folder := found.Folder
	if home, err := os.UserHomeDir(); err == nil {
		if rest, isInside := strings.CutPrefix(folder, home); isInside {
			folder = "~" + rest
		}
	}
	return nodelink.GrownFolder{Folder: folder, Bytes: found.Bytes, Since: found.Since.UTC()}
}
