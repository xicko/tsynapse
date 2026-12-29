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

func hasOwnMounts(t *testing.T) bool {
	t.Helper()
	if os.Getenv(inOwnMounts) != "" {
		return true
	}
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
	return false
}

func (b *bench) mount(source, path, kind string, flags uintptr) {
	b.Helper()
	full := filepath.Join(b.home, path)
	if err := syscall.Mount(source, full, kind, flags, ""); err != nil {
		b.Skipf("this computer does not mount a folder: %v", err)
	}
	b.Cleanup(func() { _ = syscall.Unmount(full, syscall.MNT_DETACH) })
}

func TestDeletingLeavesAFolderThatIsMountedThere(t *testing.T) {
	if !hasOwnMounts(t) {
		return
	}
	b := newBench(t)
	b.throwsInto()
	b.write("precious/keep.txt", "system/home/", "system/a.txt")
	b.mount(filepath.Join(b.home, "precious"), "system/home", "", syscall.MS_BIND)
	b.works()
	b.wantLeft(jobTrash, []string{"a.txt", "home"})
	b.wantLeft(jobDelete, []string{"home"})
}

func TestAMoveToAnotherDiskLeavesAFolderThatIsMountedThere(t *testing.T) {
	if !hasOwnMounts(t) {
		return
	}
	b := newBench(t)
	b.write("precious/keep.txt", "system/home/", "system/a.txt", "far/")
	b.mount(filepath.Join(b.home, "precious"), "system/home", "", syscall.MS_BIND)
	b.mount("none", "far", "tmpfs", 0)
	b.works()
	told := b.ended(b.carry(jobMove, "far", "", "system").ID)
	if told.DoneFiles != 1 || told.ProblemCount != 1 || told.Problems[0].Path != "system/home" || b.content("precious/keep.txt") != "precious/keep.txt" || b.content("far/system/a.txt") != "system/a.txt" {
		t.Errorf("the job ended as %+v", told)
	}
}

func (b *bench) wantLeft(kind string, left []string) {
	b.Helper()
	told := b.ended(b.start(kind, "system").ID)
	if told.ProblemCount == 0 || told.Problems[0].Code != nodelink.CodeExplorerDenied || !slices.Equal(b.left("system"), left) || b.content("precious/keep.txt") != "precious/keep.txt" {
		b.Errorf("%s ended as %+v with %q", kind, told, b.left("system"))
	}
}
