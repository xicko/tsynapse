//go:build linux

package explorer

import (
	"bytes"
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
	var printed bytes.Buffer
	again.Stdout, again.Stderr = &printed, &printed
	if err := again.Start(); err != nil {
		t.Skipf("this computer gives a test no mounts of its own: %v", err)
	}
	if err := again.Wait(); err != nil {
		t.Errorf("%v: %s", err, printed.String())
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

func TestAMoveToAnotherDiskKeepsMarksAndRulesOrSaysSo(t *testing.T) {
	if !hasOwnMounts(t) {
		return
	}
	for _, kind := range []string{"tmpfs", "ramfs", "the same disk"} {
		t.Run(kind, func(t *testing.T) {
			b := newBench(t)
			b.write("one/a.txt", "one/b.txt", "far/")
			job, left := jobCopy, 2
			if kind != "the same disk" {
				job, left = jobMove, 1
				b.mount("none", "far", kind, 0)
			}
			b.works()
			rules := "\x02\x00\x00\x00\x01\x00\x06\x00\xff\xff\xff\xff\x02\x00\x04\x00\x00\x00\x00\x00\x04\x00\x00\x00\xff\xff\xff\xff\x10\x00\x04\x00\xff\xff\xff\xff\x20\x00\x00\x00\xff\xff\xff\xff"
			b.mark("one/a.txt", "user.note", "of the file")
			b.mark("one/a.txt", linuxRules, rules)
			b.write("far/probe.txt")
			keeps := func(name string) bool {
				return syscall.Setxattr(filepath.Join(b.home, "far", "probe.txt"), name, []byte(rules), 0) == nil
			}
			keepsNotes, keepsRules := keeps("user.note"), keeps(linuxRules)
			var reasons []string
			if !keepsNotes {
				reasons = append(reasons, errNoMarks.Message)
			}
			if !keepsRules {
				reasons = append(reasons, errNoRules.Message)
			}
			b.mark("one/b.txt", ofBrowsers[0], "https://example.com")
			told := b.ended(b.carry(job, "far", "", "one").ID)
			var said []string
			for _, problem := range told.Problems {
				said = append(said, problem.Reason)
			}
			if told.State != jobDone || told.DoneFiles != 2 || !slices.Equal(said, reasons) || b.content("far/one/a.txt") != "one/a.txt" || len(b.left(".")) != left {
				t.Errorf("the job ended as %+v", told)
			}
			arrived := filepath.Join(b.home, "far", "one", "a.txt")
			if note, kept := readMark(arrived, "user.note"), readMark(arrived, linuxRules); (note == "of the file") != keepsNotes || (kept == rules) != keepsRules {
				t.Errorf("%q and %q arrived", note, kept)
			}
		})
	}
}

func (b *bench) wantLeft(kind string, left []string) {
	b.Helper()
	told := b.ended(b.start(kind, "system").ID)
	if told.ProblemCount == 0 || told.Problems[0].Code != nodelink.CodeExplorerDenied || !slices.Equal(b.left("system"), left) || b.content("precious/keep.txt") != "precious/keep.txt" {
		b.Errorf("%s ended as %+v with %q", kind, told, b.left("system"))
	}
}
