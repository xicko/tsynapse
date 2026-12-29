package adb

import (
	"errors"
	"testing"
)

func TestAMissingADBNamesTheCommandThatInstallsIt(t *testing.T) {
	t.Parallel()
	const unknown = "adb was not found. Install the Android platform tools, or set TSYN_ADB_PATH"
	for name, test := range map[string]struct {
		system, manager, wanted, want string
	}{
		"macOS with Homebrew":        {"darwin", "brew", "adb", "adb was not found. Install it with “brew install --cask android-platform-tools”, or set TSYN_ADB_PATH"},
		"Debian and Ubuntu":          {"linux", "apt", "adb", "adb was not found. Install it with “sudo apt install adb”, or set TSYN_ADB_PATH"},
		"Fedora":                     {"linux", "dnf", "adb", "adb was not found. Install it with “sudo dnf install android-tools”, or set TSYN_ADB_PATH"},
		"Arch":                       {"linux", "pacman", "adb", "adb was not found. Install it with “sudo pacman -S android-tools”, or set TSYN_ADB_PATH"},
		"Windows":                    {"windows", "winget", "adb", "adb was not found. Install it with “winget install Google.PlatformTools”, or set TSYN_ADB_PATH"},
		"macOS without one":          {"darwin", "", "adb", unknown},
		"Linux without one":          {"linux", "", "adb", unknown},
		"Windows without one":        {"windows", "", "adb", unknown},
		"another system":             {"freebsd", "pkg", "adb", unknown},
		"a path that somebody typed": {"darwin", "brew", "/opt/tools/adb", unknown},
	} {
		err := howToInstall(test.system, test.wanted, errors.New("adb was not found"), func(program string) bool { return program == test.manager })
		if err.Error() != test.want {
			t.Errorf("%s: %q, want %q", name, err, test.want)
		}
	}
}
