package room

import (
	"context"
	"os/exec"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	scriptProgram = "/usr/bin/osascript"

	askForRoom = `ObjC.import('Foundation');
function run([folder]) {
  const found = Ref();
  const key = $.NSURLVolumeAvailableCapacityForImportantUsageKey;
  $.NSURL.fileURLWithPath(folder).getResourceValueForKeyError(found, key, null);
  return String(ObjC.unwrap(found[0]));
}`
)

func places(_ context.Context, home string) []place {
	return []place{{folder: home, role: nodelink.DiskHome}}
}

func freeable(ctx context.Context, folder string) (int64, bool) {
	answer, err := exec.CommandContext(ctx, scriptProgram, "-l", "JavaScript", "-e", askForRoom, folder).Output()
	if err != nil {
		return 0, false
	}
	return bytesOf(string(answer))
}
