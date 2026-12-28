//go:build unix

package folders

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func homeWith(t *testing.T, folders ...string) string {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, folder := range folders {
		if err := os.MkdirAll(filepath.Join(home, folder), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return home
}

func TestOnlyHarmlessFoldersOfTheHomeFolder(t *testing.T) {
	t.Parallel()
	home, elsewhere := homeWith(t, ".ssh", "code/app/.git", "code/app/docs", "Notes/old/.git", "Shared/.stfolder", "Plain/deep", "Servers/hub/backups", "go/Bin", "Tools/deep/bin", "Documents/PowerShell"), t.TempDir()
	for name, target := range map[string]string{"keys": filepath.Join(home, ".ssh"), "out": elsewhere, "near": filepath.Join(home, "Plain"), "dead": filepath.Join(home, "nowhere")} {
		if err := os.Symlink(target, filepath.Join(home, name)); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"file", "Servers/hub/hub.env"} {
		if err := os.WriteFile(filepath.Join(home, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for path, want := range map[string]error{
		"~/Synced/Personal":                     nil,
		"Plain/deep":                            nil,
		filepath.Join(home, "Plain"):            nil,
		"~/near/deep":                           nil,
		"~/Documents/Letters":                   nil,
		"~":                                     errHome,
		"~/Plain/..":                            errHome,
		home:                                    errHome,
		"/etc":                                  errOutside,
		"~/../other":                            errOutside,
		"~/out/files":                           errOutside,
		"~/dead/files":                          errOutside,
		"~/a\nb":                                errOutside,
		"~/.ssh":                                errHidden,
		"~/Plain/.config/x":                     errHidden,
		"~/keys":                                errHidden,
		"~/library/LaunchAgents":                errSystem,
		"~/AppData/Roaming":                     errSystem,
		"~/bin":                                 errStarts,
		"~/snap/firefox/common":                 errSystem,
		"~/scoop/apps":                          errStarts,
		"~/go/bin":                              errStarts,
		"~/miniconda3/BIN/deep":                 errStarts,
		"~/new/bin. ":                           errStarts,
		"~/node_modules/a":                      errStarts,
		"~/Documents/PowerShell":                errStarts,
		"~/Documents/WindowsPowerShell/Modules": errStarts,
		"~/go":                                  refusal("programs start from the folder Bin in it, so it is never synced"),
		"~/Tools":                               nil,
		"~/Documents":                           nil,
		"~/OneDrive - Example/Letters":          errCloud,
		"~/code/app":                            errRepository,
		"~/code/app/docs":                       errRepository,
		"~/Notes":                               errRepository,
		"~/Servers":                             errHub,
		"~/Servers/hub":                         errHub,
		"~/Servers/hub/backups":                 errHub,
		"~/Servers/hub/new":                     errHub,
		"~/Shared":                              errSyncthing,
		"~/file":                                errNoFolder,
	} {
		at, err := rules{home: home, system: "linux"}.find("", path)
		if err == nil {
			_, err = survey(context.Background(), at, "")
		}
		if !errors.Is(err, want) {
			t.Errorf("%q: %v, want %v", path, err, want)
		}
	}
	if _, err := (rules{home: home, system: "darwin"}).find("", "~/Documents/Letters"); !errors.Is(err, errAsks) {
		t.Errorf("macOS would ask on its screen: %v", err)
	}
}

func TestAPlaceWithoutRightsIsNotCalledAFile(t *testing.T) {
	t.Parallel()
	home := homeWith(t, "locked/deep")
	locked := filepath.Join(home, "locked")
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o700) })
	if _, err := os.Lstat(filepath.Join(locked, "deep")); err == nil {
		t.Skip("this user may look into every folder")
	}
	_, err := rules{home: home, system: "linux"}.find("", "~/locked/deep")
	if want := "this computer cannot use the folder: permission denied"; reasonOf(err) != want {
		t.Fatalf("the reason is %q, want %q", reasonOf(err), want)
	}
}

func TestAFolderGetsAPlaceFromItsName(t *testing.T) {
	t.Parallel()
	home := homeWith(t)
	for name, want := range map[string]string{"Personal": "~/Synced/Personal", "../.ssh": "", "Bills / 2026": ""} {
		at, err := rules{home: home, system: "linux"}.find(name, "")
		if err != nil {
			t.Fatalf("%q: %v", name, err)
		}
		if want != "" && at.shown != want || filepath.Dir(at.full) != filepath.Join(home, "Synced") {
			t.Errorf("%q goes to %s, %s", name, at.shown, at.full)
		}
	}
}
