package tmux

import (
	"cmp"
	"regexp"
	"strconv"
)

type version struct {
	major int
	minor int
}

var firstNumbers = regexp.MustCompile(`^(?:tmux )?(?:next-)?(\d+)\.(\d+)`)

func versionOf(printed string) (found version, isKnown bool) {
	parts := firstNumbers.FindStringSubmatch(printed)
	if parts == nil {
		return version{}, false
	}
	major, majorErr := strconv.Atoi(parts[1])
	minor, minorErr := strconv.Atoi(parts[2])
	return version{major: major, minor: minor}, cmp.Or(majorErr, minorErr) == nil
}

func (v version) isAtLeast(major, minor int) bool {
	return v.major > major || v.major == major && v.minor >= minor
}
