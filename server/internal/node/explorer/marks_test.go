//go:build unix

package explorer

import (
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

func (b *bench) mark(path, name, value string) {
	b.Helper()
	if err := unix.Setxattr(filepath.Join(b.home, path), name, []byte(value), 0); err != nil {
		b.Skipf("this disk keeps no marks: %v", err)
	}
}

func readMark(path, name string) string {
	value := make([]byte, 1<<10)
	size, err := unix.Getxattr(path, name, value)
	if err != nil {
		return err.Error()
	}
	return string(value[:size])
}

func TestACopyKeepsTheMarksOfAFileAndAFolder(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.works()
	b.write("one/a.txt", "to/")
	b.mark("one", "user.note", "of the folder")
	b.mark("one/a.txt", "user.note", "of the file")
	told := b.ended(b.carry(jobCopy, "to", "", "one").ID)
	folder, file := readMark(filepath.Join(b.home, "to", "one"), "user.note"), readMark(filepath.Join(b.home, "to", "one", "a.txt"), "user.note")
	if told.ProblemCount != 0 || folder != "of the folder" || file != "of the file" {
		t.Errorf("the job is %+v, with %q and %q", told, folder, file)
	}
}
