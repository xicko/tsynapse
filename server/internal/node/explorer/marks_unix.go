//go:build unix

package explorer

import (
	"errors"
	"os"
	"strings"

	"golang.org/x/sys/unix"
)

const keepsMarks = true

func marksOf(file *os.File) map[string]int {
	handle := int(file.Fd())
	size, err := unix.Flistxattr(handle, nil)
	if err != nil || size == 0 {
		return nil
	}
	list := make([]byte, size)
	if size, err = unix.Flistxattr(handle, list); err != nil {
		return nil
	}
	marks := map[string]int{}
	for name := range strings.SplitSeq(strings.TrimRight(string(list[:size]), "\x00"), "\x00") {
		if size, err := unix.Fgetxattr(handle, name, nil); err == nil && isMark(name) {
			marks[name] = size
		}
	}
	return marks
}

func missingMarks(from, to *os.File) error {
	return missingIn(marksOf(to), from)
}

func marksOutside(from *os.File) error {
	return missingIn(nil, from)
}

func missingIn(there map[string]int, from *os.File) (missing error) {
	for name, size := range marksOf(from) {
		if arrived, isThere := there[name]; isThere && arrived == size {
			continue
		}
		if loss := lossOf(name); !errors.Is(missing, loss) {
			missing = errors.Join(missing, loss)
		}
	}
	return missing
}

func hasRoomFor(file *os.File, marks map[string]int) bool {
	var disk unix.Statfs_t
	if err := unix.Fstatfs(int(file.Fd()), &disk); err != nil || disk.Blocks == 0 {
		return true
	}
	need := 0
	for _, size := range marks {
		need += size
	}
	return float64(need) <= float64(disk.Bavail)*float64(disk.Bsize)
}
