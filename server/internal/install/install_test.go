package install

import (
	"bytes"
	"errors"
	"io/fs"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node/seat"
	"github.com/xicko/tsynapse/server/internal/node/succession"
)

var ourHub = Options{Hub: hubAddress, HubDevice: hubDevice}

func TestANewComputerBecomesANode(t *testing.T) {
	for _, system := range everySystem {
		t.Run(system, func(t *testing.T) {
			laptop := newMachine(t, system)
			output := laptop.mustInstall(t, ourHub)
			wantText(t, output, "linked to "+hubAddress, "hub.sh trust adb:"+laptopDevice)
			if read(t, laptop.program()) != "the first version" {
				t.Error("the program is another one")
			}
			wantMode(t, laptop.program(), 0o755)
			wantMode(t, laptop.settingsFile(), 0o600)
			wantMode(t, laptop.folder(), 0o700)
			want := map[string]string{hubSetting: hubAddress, deviceSetting: hubDevice, capabilitiesSetting: firstCapabilities, logSetting: laptop.logFile(), pathSetting: laptop.searchPath}
			if system == "windows" {
				delete(want, pathSetting)
			}
			if values := laptop.values(t); !maps.Equal(values, want) {
				t.Errorf("settings = %v, want %v", values, want)
			}
			if !laptop.ran(starting[system]) {
				t.Errorf("nothing was started: %q", laptop.commands)
			}
		})
	}
}

func TestInstallingAgainUpdatesTheProgramAndKeepsTheSettings(t *testing.T) {
	for _, system := range everySystem {
		t.Run(system, func(t *testing.T) {
			laptop := newMachine(t, system)
			laptop.mustInstall(t, Options{Hub: hubAddress, HubDevice: hubDevice, Capabilities: "battery,Terminal, wake,battery"})
			if err := appendTo(laptop.settingsFile(), "TSYN_LOG_LEVEL=debug\n"); err != nil {
				t.Fatal(err)
			}
			before, files := laptop.values(t), laptop.files(t)
			laptop.answers["launchctl print gui/501/"+launchdLabel] = func() (string, error) { return "", nil }
			laptop.answers["loginctl show-user"] = func() (string, error) { return "Linger=yes", nil }
			for _, content := range []string{"the second version", "the third version"} {
				laptop.download(t, content)
				laptop.mustInstall(t, ourHub)
				if read(t, laptop.program()) != content {
					t.Errorf("%s was not put in place", content)
				}
			}
			if after := laptop.values(t); !maps.Equal(after, before) || after[capabilitiesSetting] != "battery,terminal,wake" {
				t.Errorf("settings = %v, want %v", after, before)
			}
			if system != "windows" {
				if after := laptop.files(t); !slices.Equal(after, files) {
					t.Errorf("files = %q, want %q", after, files)
				}
			}
			if system == "darwin" && (laptop.ran("bootout") || !laptop.ran("kickstart -k gui/501/"+launchdLabel)) {
				t.Errorf("a node that did not change is not restarted in one step: %q", laptop.commands)
			}
			if system == "windows" && len(laptop.Place().Replaced()) != 1 {
				t.Errorf("old programs pile up: %q", laptop.Place().Replaced())
			}
		})
	}
}

func TestAChoiceOfTheOwnerIsKept(t *testing.T) {
	for setting, choice := range map[string]Options{
		awakeSetting:   {StayAwake: "false"},
		backupsSetting: {KeepBackups: "false"},
		updateSetting:  {Update: "false"},
	} {
		laptop := newMachine(t, "linux")
		laptop.mustInstall(t, ourHub)
		if value, set := laptop.values(t)[setting]; set {
			t.Fatalf("%s = %q without a choice", setting, value)
		}
		laptop.mustInstall(t, choice)
		laptop.mustInstall(t, Options{})
		if value := laptop.values(t)[setting]; value != "false" {
			t.Fatalf("%s = %q, want the choice of the owner", setting, value)
		}
	}
}

func TestInstallingFromTheInstalledProgramOnlyRestarts(t *testing.T) {
	laptop := newMachine(t, "linux")
	laptop.mustInstall(t, ourHub)
	kept := []string{laptop.Place().Previous(), laptop.UpdateRecord()}
	for _, path := range kept {
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	laptop.executable = laptop.program()
	laptop.mustInstall(t, Options{})
	if read(t, laptop.program()) != "the first version" || !laptop.ran("restart") {
		t.Fatalf("commands %q", laptop.commands)
	}
	for _, path := range kept {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("the way back to the version before is lost: %v", err)
		}
	}
}

func TestOnlyANewInstallationMayTurnTheComputerOff(t *testing.T) {
	for _, system := range everySystem {
		t.Run(system, func(t *testing.T) {
			laptop := newMachine(t, system)
			laptop.mustInstall(t, ourHub)
			laptop.mustInstall(t, ourHub)
			if capabilities := laptop.values(t)[capabilitiesSetting]; capabilities != "battery,wake,adb,power" {
				t.Fatalf("a new installation may use %q", capabilities)
			}
			older := laptop.values(t)
			delete(older, capabilitiesSetting)
			if err := config.WriteFile(laptop.settingsFile(), older); err != nil {
				t.Fatal(err)
			}
			laptop.mustInstall(t, ourHub)
			if capabilities, isSet := laptop.values(t)[capabilitiesSetting]; isSet {
				t.Fatalf("an update turned on %q", capabilities)
			}
		})
	}
}

func TestAnotherHubGetsNoShell(t *testing.T) {
	for name, test := range map[string]struct {
		next Options
		want string
	}{
		"another device":              {Options{Hub: "http://hub.example.ts.net:7420", HubDevice: "nOTHER9CNTRL"}, "wake"},
		"another address, no device":  {Options{Hub: "http://other.example.ts.net:7420"}, "wake"},
		"the same device, moved":      {Options{Hub: "http://100.64.0.9:80", HubDevice: hubDevice}, "wake,terminal,agent,notifications,files"},
		"another device, asked again": {Options{Hub: hubAddress, HubDevice: "nOTHER9CNTRL", Capabilities: "terminal"}, "terminal"},
	} {
		t.Run(name, func(t *testing.T) {
			laptop := newMachine(t, "linux")
			laptop.mustInstall(t, Options{Hub: hubAddress, HubDevice: hubDevice, Capabilities: "wake,terminal,agent,notifications,files", AgentRoots: "~/code,/srv/code", ReceiveDir: laptop.home})
			output := laptop.mustInstall(t, test.next)
			values := laptop.values(t)
			if values[capabilitiesSetting] != test.want || values[hubSetting] != test.next.Hub || values[deviceSetting] != test.next.HubDevice {
				t.Fatalf("settings = %v", values)
			}
			if told := strings.Contains(output, "it may not use terminal, agent, notifications, files here"); told != (test.want == "wake") {
				t.Errorf("told = %v in:\n%s", told, output)
			}
		})
	}
}

func TestTheNodeStaysWithTheDeviceOfItsHub(t *testing.T) {
	for name, next := range map[string]Options{
		"by hand":                        {Hub: hubAddress},
		"by hand, with more to allow":    {Hub: hubAddress, Capabilities: "terminal,wake"},
		"only a newer version of itself": {},
	} {
		t.Run(name, func(t *testing.T) {
			laptop := newMachine(t, "linux")
			laptop.mustInstall(t, Options{Hub: hubAddress, HubDevice: hubDevice, Capabilities: "terminal"})
			laptop.mustInstall(t, next)
			if device := laptop.values(t)[deviceSetting]; device != hubDevice {
				t.Fatalf("the node accepts the device %q as its hub, want %q", device, hubDevice)
			}
		})
	}
}

func TestANodeForOneThingDoesNotGetMoreFromAnotherHub(t *testing.T) {
	laptop := newMachine(t, "linux")
	laptop.mustInstall(t, Options{Hub: hubAddress, HubDevice: hubDevice, Capabilities: "terminal"})
	laptop.mustInstall(t, Options{Hub: hubAddress, HubDevice: "nOTHER9CNTRL"})
	if capabilities := laptop.values(t)[capabilitiesSetting]; capabilities != "battery" {
		t.Fatalf("capabilities = %q", capabilities)
	}
}

func TestBadOptionsChangeNothing(t *testing.T) {
	for name, test := range map[string]struct {
		options Options
		problem string
	}{
		"no hub":                   {Options{}, "name the hub"},
		"an unknown capability":    {Options{Hub: hubAddress, Capabilities: "battery,shell"}, `"shell" is not a capability`},
		"agent without folders":    {Options{Hub: hubAddress, Capabilities: "agent"}, "--agent-roots"},
		"files without a folder":   {Options{Hub: hubAddress, Capabilities: "files"}, "--receive-dir"},
		"files in a relative path": {Options{Hub: hubAddress, Capabilities: "files", ReceiveDir: "in"}, `"in" is not a full path`},
		"awake for how long":       {Options{Hub: hubAddress, StayAwake: "always"}, "--stay-awake is either true or false"},
		"updates of what":          {Options{Hub: hubAddress, Update: "weekly"}, "--update is either true or false"},
		"a key that is none":       {Options{Hub: hubAddress, ReleaseKey: "abc"}, "--release-key"},
		"copies of how many":       {Options{Hub: hubAddress, KeepBackups: "7"}, "--keep-backups is either true or false"},
		"agent in a relative path": {Options{Hub: hubAddress, Capabilities: "agent", AgentRoots: "code"}, `"code" is not a full path`},
	} {
		t.Run(name, func(t *testing.T) {
			laptop := newMachine(t, "linux")
			if _, err := laptop.install(t, test.options); err == nil || !strings.Contains(err.Error(), test.problem) {
				t.Fatalf("Install() = %v, want %q", err, test.problem)
			}
			if files := laptop.files(t); len(files) > 0 || len(laptop.commands) > 0 {
				t.Fatalf("files %q, commands %q", files, laptop.commands)
			}
		})
	}
}

func TestAFolderFullOfRepositoriesIsSuggestedForAgents(t *testing.T) {
	laptop := newMachine(t, "linux")
	for _, folder := range []string{"code/shop", "code/clients/site", "code/notes", "dotfiles"} {
		if err := os.MkdirAll(filepath.Join(laptop.home, folder, ".git"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	_, err := laptop.install(t, Options{Hub: hubAddress, Capabilities: "agent"})
	if err == nil || !strings.Contains(err.Error(), `3 Git repositories in ~/code, so this may be the one: --agent-roots "~/code"`) {
		t.Fatalf("Install() = %v", err)
	}
	if _, err := os.Stat(laptop.settingsFile()); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("a folder was chosen without a question: %v", err)
	}
}

func TestOnlyTheRightAccountInstalls(t *testing.T) {
	for _, system := range everySystem {
		laptop := newMachine(t, system)
		laptop.account.Privileged = system != "windows"
		if _, err := laptop.install(t, ourHub); err == nil {
			t.Errorf("%s accepts the account", system)
		}
		if files := laptop.files(t); len(files) > 0 || len(laptop.commands) > 0 {
			t.Errorf("%s: files %q, commands %q", system, files, laptop.commands)
		}
	}
}

func TestANodeThatDoesNotLinkSaysWhy(t *testing.T) {
	laptop := newMachine(t, "linux")
	laptop.patience = 500 * time.Millisecond
	if err := os.MkdirAll(laptop.folder(), 0o700); err != nil {
		t.Fatal(err)
	}
	old := `{"time":"2026-12-01T00:00:00Z","msg":"linked to the hub"}` + "\nnot JSON\n"
	if err := appendTo(laptop.logFile(), old); err != nil {
		t.Fatal(err)
	}
	laptop.log = `{"time":%q,"msg":"the hub link is down","reason":"100.64.0.1 is not reached through Tailscale, is it connected?"}`
	_, err := laptop.install(t, ourHub)
	if err == nil {
		t.Fatal("an old entry of the log counts as a link")
	}
	wantText(t, err.Error(), "is it connected?", "keeps trying", laptop.logFile())

	laptop.log = `{"time":%q,"msg":"nothing useful"}`
	if _, err = laptop.install(t, ourHub); err == nil || !strings.Contains(err.Error(), silentNode) {
		t.Fatalf("Install() = %v", err)
	}
}

func TestALogInAnotherPlaceIsRead(t *testing.T) {
	laptop := newMachine(t, "linux")
	laptop.mustInstall(t, ourHub)
	other := filepath.Join(t.TempDir(), "my node.log")
	if err := os.Remove(laptop.logFile()); err != nil {
		t.Fatal(err)
	}
	values := laptop.values(t)
	values[logSetting] = other
	if err := config.WriteFile(laptop.settingsFile(), values); err != nil {
		t.Fatal(err)
	}
	wantText(t, laptop.mustInstall(t, ourHub), "linked to "+hubAddress)
	laptop.patience = 500 * time.Millisecond
	laptop.log = `{"time":%q,"msg":"nothing useful"}`
	if _, err := laptop.install(t, ourHub); err == nil || !strings.Contains(err.Error(), "its log is in "+other) {
		t.Fatalf("Install() = %v, want the name of the log", err)
	}
}

func TestTheLogAlwaysTellsWhetherTheNodeIsLinked(t *testing.T) {
	path := filepath.Join(t.TempDir(), "node.log")
	started := time.Now()
	var output bytes.Buffer
	logger := slog.New(NewProgressHandler(&output, slog.LevelError)).With("part", "node").WithGroup("more")
	logger.Info("another message")
	logger.Warn("another warning")
	logger.Warn("a capability is off", "reason", "none")
	logger.Info("linked to the hub")
	logger.Error("another error")
	if err := os.WriteFile(path, output.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	if seen := readProgress(path, started); !seen.linked || len(seen.missing) != 1 {
		t.Fatalf("progress = %+v", seen)
	}
	if text := output.String(); strings.Count(text, "\n") != 3 || !strings.Contains(text, "another error") {
		t.Fatalf("the log has more than was asked for:\n%s", text)
	}
}

func TestWhatIsMissingIsNamedAndNotTrusted(t *testing.T) {
	laptop := newMachine(t, "linux")
	laptop.log = `{"time":%[1]q,"msg":"a capability is off","capability":"adb","reason":"adb was not found"}` + "\n" + `{"time":%[1]q,"msg":"linked to the hub"}`
	output := laptop.mustInstall(t, Options{Hub: hubAddress, Capabilities: "adb,terminal,wake"})
	wantText(t, output, "adb is off: adb was not found", "hub.sh trust terminal:"+laptopDevice)
	if strings.Contains(output, "adb:"+laptopDevice) {
		t.Errorf("a capability that is off should be trusted:\n%s", output)
	}
}

func TestWhatCameInTheMeantimeIsNotMissing(t *testing.T) {
	laptop := newMachine(t, "linux")
	laptop.log = `{"time":%[1]q,"msg":"a capability is off","capability":"adb","reason":"adb was not found"}` + "\n" +
		`{"time":%[1]q,"msg":"a capability is on again","capability":"adb"}` + "\n" + `{"time":%[1]q,"msg":"linked to the hub"}`
	output := laptop.mustInstall(t, Options{Hub: hubAddress, Capabilities: "adb,wake"})
	wantText(t, output, "hub.sh trust adb:"+laptopDevice)
	if strings.Contains(output, "adb is off") {
		t.Errorf("a capability that works is said to be off:\n%s", output)
	}
}

func TestTwoNodesOnOneComputerAreNoticed(t *testing.T) {
	laptop := newMachine(t, "darwin")
	if err := os.MkdirAll(filepath.Join(laptop.configs, desktopFolderName), 0o700); err != nil {
		t.Fatal(err)
	}
	wantText(t, laptop.mustInstall(t, ourHub), "leaves the work to this one")
}

func TestUninstallingRemovesEverything(t *testing.T) {
	for _, system := range everySystem {
		t.Run(system, func(t *testing.T) {
			laptop := newMachine(t, system)
			laptop.mustInstall(t, ourHub)
			laptop.download(t, "the second version")
			laptop.mustInstall(t, ourHub)
			place := laptop.Place()
			for _, path := range []string{place.Next(), place.Previous(), place.Part("0123"), laptop.UpdateRecord()} {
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
			states := filepath.Join(laptop.folder(), filesName)
			if err := errors.Join(os.MkdirAll(states, 0o700), os.WriteFile(filepath.Join(states, "a.json"), nil, 0o600)); err != nil {
				t.Fatal(err)
			}
			for _, unfinished := range []int{1, 0} {
				laptop.mustUninstall(t)
				if laptop.discarded != unfinished {
					t.Fatalf("%d unfinished files were known when they had to be removed, want %d", laptop.discarded, unfinished)
				}
				if files := laptop.files(t); !slices.Equal(files, []string{filepath.Join("programs", "another-program")}) {
					t.Fatalf("left behind: %q", files)
				}
			}
		})
	}
}

func TestUninstallingTakesTheHubOutOfTheStartMenu(t *testing.T) {
	laptop := newMachine(t, "windows")
	laptop.mustInstall(t, ourHub)
	menu := filepath.Join(laptop.configs, "Microsoft", "Windows", "Start Menu", "Programs")
	made := []string{filepath.Join(menu, "tsynapse.lnk"), filepath.Join(laptop.programs, "tsynapse.ico")}
	kept := filepath.Join(menu, "another.lnk")
	if err := os.MkdirAll(menu, 0o700); err != nil {
		t.Fatal(err)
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

func TestAComputerThatGotItsNodeBackKeepsItAfterARestart(t *testing.T) {
	laptop := newMachine(t, "windows")
	laptop.mustInstall(t, ourHub)
	running := laptop.program()
	laptop.remove = func(path string) error {
		if path == running {
			return errors.New("the program runs")
		}
		return os.Remove(path)
	}
	var atRestart []string
	laptop.atRestart = func(path string) error {
		atRestart = append(atRestart, path)
		return nil
	}
	laptop.mustUninstall(t)
	if _, err := os.Stat(running); !os.IsNotExist(err) {
		t.Fatalf("the program is still in its place: %v", err)
	}
	restart := func() {
		for _, path := range atRestart {
			_ = os.Remove(path)
		}
	}
	laptop.mustInstall(t, ourHub)
	restart()
	if read(t, laptop.program()) != "the first version" {
		t.Fatal("the program is another one")
	}

	laptop.mustUninstall(t)
	restart()
	if files := laptop.files(t); len(files) > 0 {
		t.Fatalf("left behind: %q", files)
	}
	if _, err := os.Stat(laptop.programs); !os.IsNotExist(err) {
		t.Fatalf("the program folder was left behind: %v", err)
	}
}

func TestAHubThatMovedKeepsWhatItMayDo(t *testing.T) {
	laptop := newMachine(t, "linux")
	laptop.mustInstall(t, Options{Hub: hubAddress, HubDevice: hubDevice, Capabilities: "wake,terminal"})
	moved := succession.Hub{Device: hubDevice, PublicKey: []byte("a key"), MovedTo: "nNEW2CNTRL"}
	if err := succession.Write(laptop.folder(), moved); err != nil {
		t.Fatal(err)
	}
	laptop.mustInstall(t, Options{Hub: hubAddress, HubDevice: "nNEW2CNTRL"})
	if values := laptop.values(t); values[capabilitiesSetting] != "wake,terminal" || values[deviceSetting] != "nNEW2CNTRL" {
		t.Fatalf("the settings are %v", values)
	}
	laptop.mustInstall(t, Options{Hub: hubAddress, HubDevice: "nOTHER9CNTRL"})
	if values := laptop.values(t); values[capabilitiesSetting] != "wake" {
		t.Fatalf("a stranger may use %v", values)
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
	for _, folder := range []string{agentsName, filesName} {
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
	if strings.Count(output, "the desktop app uses it too") != 2 {
		t.Errorf("output:\n%s", output)
	}
}
