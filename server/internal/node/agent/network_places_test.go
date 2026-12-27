package agent

import (
	"errors"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

func TestATextLeadsToNoOtherComputer(t *testing.T) {
	t.Parallel()
	session, isWindows := "/work/app", runtime.GOOS == "windows"
	if isWindows {
		session = `C:\work\app`
	}
	for address, want := range map[string]bool{
		`\\server\share\plan.md`:               true,
		`\\server@SSL\share\plan.md`:           true,
		`\\?\UNC\server\share\plan.md`:         true,
		`\??\UNC\server\share\plan.md`:         true,
		`\\.\UNC\server\share\plan.md`:         true,
		"//server/share/plan.md":               true,
		`/\server/share/plan.md`:               true,
		`\/server/share/plan.md`:               true,
		"file:////server/share/plan.md":        true,
		"file://localhost//server/s/plan.md":   true,
		"file:///%2Fserver/share/plan.md":      true,
		"file:///%5Cserver/share/plan.md":      true,
		"/net/host/plan.md":                    true,
		"/NET/host/plan.md":                    true,
		"/tmp/../net/host/plan.md":             !isWindows,
		"../../net/host/plan.md":               !isWindows,
		"/Network/Servers/host/plan.md":        true,
		"/System/Volumes/Data/net/h/plan.md":   true,
		"/afs/cell/plan.md":                    true,
		"/network-notes/plan.md":               false,
		"/home/me/net/plan.md":                 false,
		"net/plan.md":                          false,
		"~/plan.md":                            false,
		"C:/work/other/plan.md":                false,
		"file:///home/me/plan.md":              false,
		"//work/app/plan.md":                   isWindows,
		filepath.Join(session, "deep/plan.md"): false,
	} {
		named := pageFiles.pathsNamed(address)
		if len(named) == 0 {
			t.Errorf("%q names nothing", address)
		}
		if isAway := slices.ContainsFunc(named, func(path string) bool { return isOnNetwork([]string{session}, path) }); isAway != want {
			t.Errorf("%q leads to another computer: %v, want %v", address, isAway, want)
		}
	}
	share := "//server/home/app"
	if isOnNetwork([]string{share}, share+"/plan.md") {
		t.Error("a session on a network drive cannot show its own files")
	}
	if _, _, err := pageFiles.read([]string{session}, "/net/host/plan.md"); !errors.Is(err, errPageElsewhere) {
		t.Errorf("a press on such a name gives %v", err)
	}
}
