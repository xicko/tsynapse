package room

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func places(_ context.Context, home string) []place {
	found := []place{{folder: home, name: driveOf(home), role: nodelink.DiskHome}}
	if system := driveOf(os.Getenv("SystemDrive")); system != "" && system != found[0].name {
		found = append(found, place{folder: system + `\`, name: system, role: nodelink.DiskSystem})
	}
	return found
}

func driveOf(folder string) string {
	drive := strings.ToUpper(filepath.VolumeName(folder))
	if len(drive) != len("C:") {
		return ""
	}
	return drive
}

func freeable(context.Context, string) (int64, bool) {
	return 0, false
}
