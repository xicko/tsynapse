package release

import (
	"fmt"
	"runtime"

	"golang.org/x/sys/unix"
)

func ThisSystem() (System, error) {
	version, err := unix.Sysctl("kern.osproductversion")
	if err != nil {
		return System{}, fmt.Errorf("ask for the version of macOS: %w", err)
	}
	system := System{OS: runtime.GOOS, Arch: runtime.GOARCH, MacOS: majorOf(version)}
	if isApple, err := unix.SysctlUint32("hw.optional.arm64"); err == nil && isApple == 1 {
		system.Arch = "arm64"
	}
	return system, nil
}
