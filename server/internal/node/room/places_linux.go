package room

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/printed"
)

const (
	kernelFile = "/proc/sys/kernel/osrelease"
	mountsFile = "/proc/self/mounts"

	registryProgram = "/Windows/System32/reg.exe"
	linuxesKey      = `HKCU\Software\Microsoft\Windows\CurrentVersion\Lxss`
)

var hostDrive struct {
	once   sync.Once
	letter string
}

func places(ctx context.Context, home string) []place {
	found := []place{{folder: home, role: nodelink.DiskHome}}
	kernel, err := os.ReadFile(kernelFile)
	if err != nil || !strings.Contains(strings.ToLower(string(kernel)), "microsoft") {
		return found
	}
	mounts, err := os.ReadFile(mountsFile)
	if err != nil {
		return found
	}
	drives := windowsDrives(string(mounts))
	hostDrive.once.Do(func() {
		hostDrive.letter = driveOfLinux(askRegistry(ctx, filepath.Join(drives[usualDrive], registryProgram)), os.Getenv("WSL_DISTRO_NAME"))
	})
	if folder, isMounted := drives[hostDrive.letter]; isMounted {
		found = append(found, place{folder: folder, name: hostDrive.letter, role: nodelink.DiskHost})
	}
	return found
}

func askRegistry(ctx context.Context, program string) string {
	answer, err := printed.Answer(exec.CommandContext(ctx, program, "query", linuxesKey, "/s"))
	if err != nil {
		return ""
	}
	return string(answer)
}

func freeable(context.Context, string) (int64, bool) {
	return 0, false
}
