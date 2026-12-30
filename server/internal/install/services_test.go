package install

import (
	"encoding/binary"
	"encoding/xml"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf16"
)

func TestTheSystemdUnit(t *testing.T) {
	laptop := newMachine(t, "linux")
	laptop.mustInstall(t, ourHub)
	unit := read(t, filepath.Join(laptop.configs, "systemd", "user", unitName))
	wantText(t, unit,
		`ExecStart="`+laptop.program()+`" "node" "--settings" "`+laptop.settingsFile()+`"`,
		"Restart=always", "StartLimitIntervalSec=0", "KillMode=process", "TimeoutStopSec=30", "WantedBy=default.target")
	want := []string{
		"loginctl show-user me --property=Linger",
		"loginctl enable-linger me",
		"systemctl --user daemon-reload",
		"systemctl --user enable " + unitName,
		"systemctl is-active ssh.service sshd.service ssh.socket sshd.socket",
		"systemctl --user restart " + unitName,
	}
	if !slices.Equal(laptop.commands, want) {
		t.Fatalf("commands = %q, want %q", laptop.commands, want)
	}
}

func TestSystemdReadsPathsAsTheyAre(t *testing.T) {
	if quoted := quoteForSystemd(`/home/a "b"/100%/$HOME\x`); quoted != `"/home/a \"b\"/100%%/$$HOME\\x"` {
		t.Fatalf("quoted = %s", quoted)
	}
}

func TestStartingWithoutALoginIsUndoneOnlyByWhoAskedForIt(t *testing.T) {
	for state, ours := range map[string]bool{"Linger=no": true, "Linger=yes": false} {
		t.Run(state, func(t *testing.T) {
			laptop := newMachine(t, "linux")
			laptop.answers["loginctl show-user"] = func() (string, error) { return state, nil }
			laptop.mustInstall(t, ourHub)
			if laptop.ran("enable-linger") != ours {
				t.Errorf("commands %q", laptop.commands)
			}
			laptop.answers["loginctl show-user"] = func() (string, error) { return "Linger=yes", nil }
			laptop.mustInstall(t, ourHub)
			laptop.mustUninstall(t)
			if laptop.ran("disable-linger") != ours {
				t.Errorf("commands %q", laptop.commands)
			}
		})
	}
}

func TestALinuxThatAsksForAnAdministratorStillGetsANode(t *testing.T) {
	laptop := newMachine(t, "linux")
	laptop.answers["loginctl enable-linger"] = func() (string, error) { return "", errors.New("access denied") }
	wantText(t, laptop.mustInstall(t, ourHub), "sudo loginctl enable-linger me", "linked to")
	laptop.mustUninstall(t)
	if laptop.ran("disable-linger") {
		t.Error("undid what it had not done")
	}
}

func TestOnlyWhoeverMissesLoginsHearsOfTheJournal(t *testing.T) {
	const offer = "sudo usermod -aG systemd-journal me"
	active := func() (string, error) { return "active", nil }
	tests := map[string]struct {
		server, journal func() (string, error)
		offers          bool
	}{
		"without an SSH server": {server: notFound, journal: notFound},
		"with the right":        {server: active, journal: func() (string, error) { return "a line", nil }},
		"without the right":     {server: active, journal: notFound, offers: true},
		"with nothing to read":  {server: active, journal: func() (string, error) { return "", nil }, offers: true},
	}
	for name, test := range tests {
		laptop := newMachine(t, "linux")
		laptop.answers["systemctl is-active"], laptop.answers["journalctl"] = test.server, test.journal
		if told := laptop.mustInstall(t, ourHub); strings.Contains(told, offer) != test.offers {
			t.Errorf("%s: %s", name, told)
		}
	}
}

func TestALinuxWithoutSystemdIsToldWhatToStart(t *testing.T) {
	laptop := newMachine(t, "linux")
	missing := func() (string, error) { return "", &exec.Error{Name: "systemctl", Err: exec.ErrNotFound} }
	laptop.answers["systemctl"], laptop.answers["loginctl"] = missing, missing
	_, err := laptop.install(t, ourHub)
	if err == nil {
		t.Fatal("nothing starts the node")
	}
	wantText(t, err.Error(), "no systemd", laptop.program()+" node --settings "+laptop.settingsFile())
	laptop.mustUninstall(t)
	if files := laptop.files(t); len(files) > 0 {
		t.Errorf("left behind: %q", files)
	}
}

func (m *machine) hasNoSession(until string) {
	m.pause = time.Millisecond
	m.answers["systemctl --user daemon-reload"] = func() (string, error) {
		if m.ran(until) {
			return "", nil
		}
		return "", errors.New("Failed to connect to bus")
	}
}

func TestALoginWithoutServicesOfItsOwnGetsThem(t *testing.T) {
	const byAdministrator = "sudo loginctl enable-linger me"
	for name, test := range map[string]struct {
		isRefused bool
		answers   string
		runsSudo  bool
		fails     bool
	}{
		"the account may do it alone":  {},
		"a person allows it with sudo": {isRefused: true, answers: "y\n", runsSudo: true},
		"a person says no":             {isRefused: true, answers: "n\n", fails: true},
		"nobody is there":              {isRefused: true, fails: true},
	} {
		t.Run(name, func(t *testing.T) {
			laptop := newMachine(t, "linux")
			laptop.answers["loginctl show-user"] = func() (string, error) {
				if laptop.ran(byAdministrator) {
					return "Linger=yes", nil
				}
				return "Linger=no", nil
			}
			laptop.hasNoSession("enable-linger")
			if test.isRefused {
				laptop.answers["loginctl enable-linger"] = func() (string, error) { return "", errors.New("access denied") }
				laptop.hasNoSession(byAdministrator)
			}
			if test.answers != "" {
				laptop.sits(test.answers)
			}
			output, err := laptop.install(t, ourHub)
			if laptop.ran(byAdministrator) != test.runsSudo || (err != nil) != test.fails {
				t.Fatalf("Install() = %v after %q\n%s", err, laptop.commands, output)
			}
			if test.fails {
				wantText(t, err.Error(), byAdministrator)
				return
			}
			if test.runsSudo {
				delete(laptop.answers, "systemctl --user daemon-reload")
				laptop.answers["loginctl disable-linger"] = func() (string, error) { return "", errors.New("access denied") }
				wantText(t, laptop.mustUninstall(t), "sudo loginctl disable-linger me", "are gone from this computer")
			}
		})
	}
}

func TestALinuxThatSystemdDidNotStartIsToldWhatToDo(t *testing.T) {
	for insideWindows, want := range map[bool]string{false: " node --settings ", true: "/etc/wsl.conf"} {
		laptop := newMachine(t, "linux")
		laptop.insideWindows = insideWindows
		laptop.hasNoSession("never")
		laptop.answers["systemctl is-system-running"] = func() (string, error) { return "offline", errors.New("exit status 1") }
		if _, err := laptop.install(t, ourHub); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("inside of Windows %t: Install() = %v, want %q", insideWindows, err, want)
		}
	}
}

func TestALinuxFilesAreGoneBeforeTheNodeStops(t *testing.T) {
	laptop := newMachine(t, "linux")
	laptop.mustInstall(t, ourHub)
	stopped := false
	laptop.answers["systemctl --user stop"] = func() (string, error) {
		stopped = true
		if files := laptop.files(t); len(files) > 0 {
			t.Errorf("a terminal of this node would end here and leave %q", files)
		}
		return "", nil
	}
	laptop.mustUninstall(t)
	if !stopped {
		t.Fatalf("the node still runs: %q", laptop.commands)
	}
}

func TestTheLaunchAgent(t *testing.T) {
	laptop := newMachine(t, "darwin")
	laptop.home += " & <co>"
	laptop.configs, laptop.programs = filepath.Join(laptop.home, "configs"), filepath.Join(laptop.home, "programs")
	laptop.mustInstall(t, ourHub)
	path := filepath.Join(laptop.home, "Library", "LaunchAgents", launchdLabel+".plist")
	var agent struct {
		Keys    []string `xml:"dict>key"`
		Strings []string `xml:"dict>array>string"`
	}
	if err := xml.Unmarshal([]byte(read(t, path)), &agent); err != nil {
		t.Fatal(err)
	}
	if want := []string{laptop.program(), "node", "--settings", laptop.settingsFile()}; !slices.Equal(agent.Strings, want) {
		t.Errorf("arguments = %q, want %q", agent.Strings, want)
	}
	if !slices.Contains(agent.Keys, "RunAtLoad") || !slices.Contains(agent.Keys, "KeepAlive") {
		t.Errorf("keys = %q", agent.Keys)
	}
	if runtime.GOOS == "darwin" {
		if output, err := exec.CommandContext(t.Context(), "plutil", "-lint", path).CombinedOutput(); err != nil {
			t.Errorf("%v: %s", err, output)
		}
	}
	want := []string{
		"launchctl print gui/501",
		"launchctl print gui/501/" + launchdLabel,
		"launchctl enable gui/501/" + launchdLabel,
		"launchctl bootstrap gui/501 " + path,
	}
	if !slices.Equal(laptop.commands, want) {
		t.Fatalf("commands = %q, want %q", laptop.commands, want)
	}
}

func TestALaunchAgentThatChangedIsLoadedAgainOnceTheOldOneIsGone(t *testing.T) {
	laptop := newMachine(t, "darwin")
	laptop.mustInstall(t, ourHub)
	path := filepath.Join(laptop.home, "Library", "LaunchAgents", launchdLabel+".plist")
	if err := os.WriteFile(path, []byte("an older form"), 0o600); err != nil {
		t.Fatal(err)
	}
	stopping := -1
	laptop.answers["launchctl bootout"] = func() (string, error) { stopping = 3; return "", nil }
	laptop.answers["launchctl print gui/501/"+launchdLabel] = func() (string, error) {
		if stopping == 0 {
			return notFound()
		}
		stopping--
		return "", nil
	}
	laptop.answers["launchctl bootstrap"] = func() (string, error) {
		if stopping != 0 {
			t.Error("loaded while the old one still stops")
		}
		return "", nil
	}
	laptop.mustInstall(t, ourHub)
	if laptop.ran("kickstart") || !laptop.ran("bootstrap") {
		t.Fatalf("commands %q", laptop.commands)
	}
}

func TestAMacWithoutALoginStartsTheNodeLater(t *testing.T) {
	laptop := newMachine(t, "darwin")
	laptop.answers["launchctl print gui/501"] = notFound
	wantText(t, laptop.mustInstall(t, ourHub), "starts at the next login")
	if laptop.ran("bootstrap") {
		t.Errorf("commands %q", laptop.commands)
	}
}

func TestTheWindowsTask(t *testing.T) {
	laptop := newMachine(t, "windows")
	laptop.account.ID = "S-1-5-21-1-2-3-1001"
	var task struct {
		User       string   `xml:"Principals>Principal>UserId"`
		Logon      string   `xml:"Principals>Principal>LogonType"`
		Rights     string   `xml:"Principals>Principal>RunLevel"`
		Boot       []string `xml:"Triggers>BootTrigger>Enabled"`
		Repeat     string   `xml:"Triggers>TimeTrigger>Repetition>Interval"`
		Instances  string   `xml:"Settings>MultipleInstancesPolicy"`
		OnBattery  string   `xml:"Settings>DisallowStartIfOnBatteries"`
		StopsAfter string   `xml:"Settings>ExecutionTimeLimit"`
		Actions    []struct {
			Command   string `xml:"Command"`
			Arguments string `xml:"Arguments"`
		} `xml:"Actions>Exec"`
	}
	laptop.answers["schtasks /Create"] = func() (string, error) {
		decoder := xml.NewDecoder(strings.NewReader(decodeUTF16(t, read(t, filepath.Join(laptop.folder(), taskFileName)))))
		decoder.CharsetReader = func(_ string, input io.Reader) (io.Reader, error) { return input, nil }
		return "", decoder.Decode(&task)
	}
	laptop.mustInstall(t, ourHub)
	if task.User != laptop.account.ID || task.Logon != "S4U" || task.Rights != "LeastPrivilege" {
		t.Errorf("the task runs as %+v", task)
	}
	if len(task.Boot) != 1 || task.Repeat != "PT1M" || task.Instances != "IgnoreNew" || task.OnBattery != "false" || task.StopsAfter != "PT0S" {
		t.Errorf("the task starts and stops as %+v", task)
	}
	if len(task.Actions) != 2 {
		t.Fatalf("the task does %+v", task.Actions)
	}
	previous := laptop.Place().Previous()
	repair, node := task.Actions[0], task.Actions[1]
	if repair.Command != `%SystemRoot%\System32\cmd.exe` || repair.Arguments != `/d /s /c "if not exist "`+laptop.program()+`" if exist "`+previous+`" move "`+previous+`" "`+laptop.program()+`""` {
		t.Errorf("a program that is missing after a power cut is brought back by %s %s", repair.Command, repair.Arguments)
	}
	if node.Command != laptop.program() || node.Arguments != `"node" "--settings" "`+laptop.settingsFile()+`"` {
		t.Errorf("the task runs %s %s", node.Command, node.Arguments)
	}
	if !strings.HasPrefix(laptop.commands[0], "icacls "+laptop.folder()+" /inheritance:r /grant:r *"+laptop.account.ID+":") {
		t.Errorf("the settings were written before the folder was closed: %q", laptop.commands)
	}
	if slices.Contains(laptop.files(t), filepath.Join("configs", folderName, taskFileName)) {
		t.Error("the description of the task was left behind")
	}
}

func decodeUTF16(t *testing.T, content string) string {
	t.Helper()
	if !strings.HasPrefix(content, "\xff\xfe") {
		t.Fatal("the task is not UTF-16 with a mark")
	}
	var units []uint16
	for index := 2; index+1 < len(content); index += 2 {
		units = append(units, binary.LittleEndian.Uint16([]byte(content[index:])))
	}
	return string(utf16.Decode(units))
}
