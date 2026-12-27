package install

import (
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/xicko/tsynapse/server/internal/node/seat"
)

func TestUninstallingRemovesEverything(t *testing.T) {
	for _, system := range everySystem {
		t.Run(system, func(t *testing.T) {
			laptop := newMachine(t, system)
			laptop.mustInstall(t, ourHub)
			laptop.download(t, "the second version")
			laptop.mustInstall(t, ourHub)
			place := laptop.Place()
			for _, path := range []string{place.Next(), place.Previous(), place.Part("0123"), laptop.UpdateRecord(), laptop.LearnedKeys()} {
				if err := os.WriteFile(path, nil, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			kept := filepath.Join(laptop.programs, "another-program")
			if err := os.WriteFile(kept, nil, 0o600); err != nil {
				t.Fatal(err)
			}
			waiting := filepath.Join(laptop.caches, cacheName)
			if err := errors.Join(os.MkdirAll(waiting, 0o700), os.WriteFile(filepath.Join(waiting, "notifications.jsonl"), nil, 0o600)); err != nil {
				t.Fatal(err)
			}
			for _, folder := range []string{filesName, terminalsName, foldersName} {
				states := filepath.Join(laptop.folder(), folder)
				if err := errors.Join(os.MkdirAll(states, 0o700), os.WriteFile(filepath.Join(states, "a.json"), nil, 0o600)); err != nil {
					t.Fatal(err)
				}
			}
			for _, unfinished := range []int{1, 0} {
				laptop.mustUninstall(t)
				if laptop.discarded != unfinished {
					t.Fatalf("%d unfinished files were known when they had to be removed, want %d", laptop.discarded, unfinished)
				}
				if laptop.ended != unfinished {
					t.Fatalf("the terminals were found %d times when they had to end, want %d", laptop.ended, unfinished)
				}
				if laptop.letGo != unfinished {
					t.Fatalf("%d folders were known when they had to be let go, want %d", laptop.letGo, unfinished)
				}
				if files := laptop.files(t); !slices.Equal(files, []string{filepath.Join("programs", "another-program")}) {
					t.Fatalf("left behind: %q", files)
				}
			}
		})
	}
}

func TestUninstallingTakesTheHubOutOfTheMenusOfWindows(t *testing.T) {
	laptop := newMachine(t, "windows")
	laptop.mustInstall(t, ourHub)
	menu := filepath.Join(laptop.configs, "Microsoft", "Windows", "Start Menu", "Programs")
	sendTo := filepath.Join(laptop.configs, "Microsoft", "Windows", "SendTo")
	made := []string{filepath.Join(menu, "tsynapse in Edge.lnk"), filepath.Join(sendTo, "tsynapse.lnk"), filepath.Join(laptop.programs, "tsynapse.ico")}
	kept := filepath.Join(menu, "tsynapse.lnk")
	for _, folder := range []string{menu, sendTo} {
		if err := os.MkdirAll(folder, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range append(made, kept) {
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	laptop.mustUninstall(t)
	for _, path := range made {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("%s is still there: %v", path, err)
		}
	}
	if _, err := os.Stat(kept); err != nil {
		t.Error(err)
	}
}

func TestUninstallingLeavesTheEntryOfTheDesktopApp(t *testing.T) {
	for arguments, stays := range map[string]bool{"--send": true, "send --ask": false} {
		t.Run(arguments, func(t *testing.T) {
			laptop := newMachine(t, "windows")
			laptop.mustInstall(t, ourHub)
			entry := filepath.Join(laptop.configs, "Microsoft", "Windows", "SendTo", "tsynapse.lnk")
			content := []byte("L\x00\x00\x00")
			for _, letter := range utf16.Encode([]rune(arguments)) {
				content = binary.LittleEndian.AppendUint16(content, letter)
			}
			if err := errors.Join(os.MkdirAll(filepath.Dir(entry), 0o700), os.WriteFile(entry, content, 0o600)); err != nil {
				t.Fatal(err)
			}
			laptop.mustUninstall(t)
			if _, err := os.Stat(entry); (err == nil) != stays {
				t.Fatalf("the entry stays: %v, want %v", err == nil, stays)
			}
		})
	}
}

func TestUninstallingRemovesWhatTheNodeWroteUntilItStopped(t *testing.T) {
	laptop := newMachine(t, "linux")
	laptop.mustInstall(t, ourHub)
	isStopped := false
	laptop.answers["systemctl --user stop"] = func() (string, error) {
		isStopped = true
		return "", os.WriteFile(laptop.Place().Part("0123"), nil, 0o600)
	}
	laptop.mustUninstall(t)
	if files := laptop.files(t); !isStopped || len(files) > 0 {
		t.Fatalf("stopped: %v, left behind: %q", isStopped, files)
	}
}

func TestUninstallingKeepsTheCopiesOfBackups(t *testing.T) {
	laptop := newMachine(t, "linux")
	laptop.mustInstall(t, ourHub)
	copies := filepath.Join(laptop.folder(), copiesName, "0197c0de-0000-7000-8000-000000000001")
	if err := errors.Join(os.MkdirAll(copies, 0o700), os.WriteFile(filepath.Join(copies, "tsynapse.tar"), nil, 0o600)); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if output := laptop.mustUninstall(t); !strings.Contains(output, "copies of the backups") {
			t.Fatalf("the owner reads nothing about the copies: %s", output)
		}
		if files := laptop.files(t); len(files) != 1 || !strings.HasSuffix(files[0], "tsynapse.tar") {
			t.Fatalf("left behind: %q", files)
		}
	}
}

func TestUninstallingKeepsWhatTheDesktopAppUses(t *testing.T) {
	laptop := newMachine(t, "linux")
	laptop.mustInstall(t, ourHub)
	if err := os.MkdirAll(filepath.Join(laptop.configs, desktopFolderName), 0o700); err != nil {
		t.Fatal(err)
	}
	var kept []string
	for _, folder := range []string{agentsName, filesName, terminalsName} {
		state := filepath.Join(laptop.folder(), folder, "state")
		if err := errors.Join(os.MkdirAll(filepath.Dir(state), 0o700), os.WriteFile(state, nil, 0o600)); err != nil {
			t.Fatal(err)
		}
		kept = append(kept, strings.TrimPrefix(state, laptop.home+string(filepath.Separator)))
	}
	for _, name := range seat.Files {
		path := filepath.Join(laptop.folder(), name)
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		kept = append(kept, strings.TrimPrefix(path, laptop.home+string(filepath.Separator)))
	}
	slices.Sort(kept)
	output := laptop.mustUninstall(t)
	if files := laptop.files(t); !slices.Equal(files, kept) || laptop.discarded != 0 {
		t.Fatalf("left behind: %q, removed %d unfinished files of the desktop app", files, laptop.discarded)
	}
	if strings.Count(output, "the desktop app uses it too") != 3 {
		t.Errorf("output:\n%s", output)
	}
}

func TestHooksThatCannotBeTakenOutHoldNoRemovalUp(t *testing.T) {
	for name, fails := range map[string]error{"taken out": nil, "not readable": errors.New("no JSON")} {
		t.Run(name, func(t *testing.T) {
			laptop := newMachine(t, "linux")
			laptop.mustInstall(t, ourHub)
			laptop.hooksFail = fails
			output, err := laptop.uninstall(t, "")
			if err != nil || laptop.forgotten != 1 {
				t.Fatalf("Uninstall() = %v, and the hooks were taken out %d times", err, laptop.forgotten)
			}
			if isSaid := strings.Contains(output, "by hand: no JSON"); isSaid != (fails != nil) {
				t.Fatalf("it said:\n%s", output)
			}
		})
	}
}
