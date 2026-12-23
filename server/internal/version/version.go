package version

import (
	"runtime/debug"
	"strconv"
)

var (
	release = ""
	builtAt = ""
)

func Current() string {
	if release != "" {
		return release
	}
	info, found := debug.ReadBuildInfo()
	if !found {
		return "development"
	}
	for _, setting := range info.Settings {
		if setting.Key == "vcs.revision" && len(setting.Value) >= 12 {
			return setting.Value[:12]
		}
	}
	return "development"
}

func BuiltAt() int64 {
	seconds, err := strconv.ParseInt(builtAt, 10, 64)
	if err != nil {
		return 0
	}
	return seconds
}
