package explorer

import (
	"os"
	"slices"
	"strings"

	"golang.org/x/sys/unix"
)

const (
	ofPerson    = "user."
	linuxRules  = "system.posix_acl_access"
	linuxHanded = "system.posix_acl_default"
)

var ofBrowsers = []string{"user.xdg.origin.url", "user.xdg.referrer.url"}

func isMark(name string) bool {
	return strings.HasPrefix(name, ofPerson) || name == linuxRules || name == linuxHanded
}

func lossOf(name string) error {
	switch {
	case !strings.HasPrefix(name, ofPerson):
		return errNoRules
	case slices.Contains(ofBrowsers, name):
		return nil
	default:
		return errNoMarks
	}
}

func keepMarks(from, to *os.File) error {
	marks := marksOf(from)
	for name, size := range marks {
		value := make([]byte, size)
		if read, err := unix.Fgetxattr(int(from.Fd()), name, value); err == nil {
			_ = unix.Fsetxattr(int(to.Fd()), name, value[:read], 0)
		}
	}
	if missing := missingMarks(from, to); missing == nil || hasRoomFor(to, marks) {
		return missing
	}
	return unix.ENOSPC
}

func keepRules(_, _ *os.File) error {
	return nil
}

func forbids(*os.File) bool {
	return true
}

func clone(*os.File, *os.Root, string) (*os.File, bool) {
	return nil, false
}

func withoutTwins(_ *os.Root, _ *os.File, names []string) []string {
	return names
}
