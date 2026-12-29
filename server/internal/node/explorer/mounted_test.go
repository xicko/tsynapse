//go:build linux

package explorer

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"syscall"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const inOwnMounts = "TSYN_TEST_OWN_MOUNTS"

func TestDeletingLeavesAFolderThatIsMountedThere(t *testing.T) {
	if os.Getenv(inOwnMounts) == "" {
		again := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^"+t.Name()+"$")
		again.Env = append(os.Environ(), inOwnMounts+"=yes")
		again.SysProcAttr = &syscall.SysProcAttr{
			Cloneflags:  syscall.CLONE_NEWUSER | syscall.CLONE_NEWNS,
			UidMappings: []syscall.SysProcIDMap{{HostID: os.Getuid(), Size: 1}},
			GidMappings: []syscall.SysProcIDMap{{HostID: os.Getgid(), Size: 1}},
		}
		if err := again.Start(); err != nil {
			t.Skipf("this computer gives a test no mounts of its own: %v", err)
		}
		if err := again.Wait(); err != nil {
			t.Error(err)
		}
		return
	}
	b := newBench(t)
	b.throwsInto()
	b.write("precious/keep.txt", "system/home/", "system/a.txt")
	mounted := filepath.Join(b.home, "system", "home")
	if err := syscall.Mount(filepath.Join(b.home, "precious"), mounted, "", syscall.MS_BIND, ""); err != nil {
		t.Skipf("this computer does not mount a folder: %v", err)
	}
	defer func() { _ = syscall.Unmount(mounted, syscall.MNT_DETACH) }()
	b.works()
	b.wantLeft(jobTrash, []string{"a.txt", "home"})
	b.wantLeft(jobDelete, []string{"home"})
}

func (b *bench) wantLeft(kind string, left []string) {
	b.Helper()
	told := b.ended(b.start(kind, "system").ID)
	if told.ProblemCount == 0 || told.Problems[0].Code != nodelink.CodeExplorerDenied || !slices.Equal(b.left("system"), left) || b.content("precious/keep.txt") != "precious/keep.txt" {
		b.Errorf("%s ended as %+v with %q", kind, told, b.left("system"))
	}
}
