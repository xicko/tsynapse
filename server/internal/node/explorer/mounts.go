package explorer

import (
	"context"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/shirou/gopsutil/v4/disk"
)

var (
	forDisks   = []string{"/media", "/run/media", "/mnt", "/Volumes"}
	forSystems = []string{"/boot", "/efi", "/snap", "/var", "/usr", "/System", "/private", "/nix", "/home", "/tmp", "/dev", "/proc", "/sys", "/run", "/etc"}
)

func mounts(ctx context.Context) []string {
	all, _ := disk.PartitionsWithContext(ctx, true)
	found := make([]string, 0, len(all))
	for _, one := range all {
		if isDiskOfPerson(one, runtime.GOOS) {
			found = append(found, one.Mountpoint)
		}
	}
	return found
}

func isDiskOfPerson(mounted disk.PartitionStat, system string) bool {
	if system == "windows" {
		return true
	}
	folder := filepath.Clean(mounted.Mountpoint)
	isBelow := func(parent string) bool { return strings.HasPrefix(folder, parent+"/") }
	switch {
	case folder == systemRoot:
		return false
	case slices.ContainsFunc(forDisks, isBelow):
		return !strings.HasPrefix(folder, "/mnt/wsl")
	case system == "darwin":
		return false
	default:
		isSystem := slices.ContainsFunc(forSystems, func(parent string) bool { return folder == parent || isBelow(parent) })
		return !isSystem && strings.HasPrefix(mounted.Device, "/dev/")
	}
}
