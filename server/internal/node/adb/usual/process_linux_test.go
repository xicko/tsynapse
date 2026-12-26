package usual

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/shirou/gopsutil/v4/common"
	"github.com/shirou/gopsutil/v4/process"
)

func TestAClockThatJumpsMakesNoOtherProgram(t *testing.T) {
	t.Parallel()
	const id = 41
	startAt := func(boot time.Time) program {
		folder := t.TempDir()
		if err := os.Mkdir(filepath.Join(folder, fmt.Sprint(id)), 0o700); err != nil {
			t.Fatal(err)
		}
		for name, content := range map[string]string{
			"stat":                     fmt.Sprintf("btime %d\n", boot.Unix()),
			"uptime":                   "7200.00 7200.00\n",
			fmt.Sprintf("%d/stat", id): "41 (adb) S 1 41 41 0 -1 0 0 0 0 0 0 0 0 0 20 0 1 0 360000 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 17 0 0 0 0 0 0 0 0 0 0 0 0 0 0\n",
		} {
			if err := os.WriteFile(filepath.Join(folder, name), []byte(content), noteMode); err != nil {
				t.Fatal(err)
			}
		}
		ctx := context.WithValue(t.Context(), common.EnvKey, common.EnvMap{common.HostProcEnvKey: folder})
		started, err := startOf(ctx, &process.Process{Pid: id})
		if err != nil {
			t.Fatal(err)
		}
		return program{ID: id, Started: started}
	}
	boot := time.Now().Add(-2 * time.Hour)
	before, after := startAt(boot), startAt(boot.Add(time.Hour))
	if !before.isSameAs(after) || before.Started != time.Hour {
		t.Fatalf("it started %s after the boot, and %s after the clock jumped", before.Started, after.Started)
	}
}
