//go:build unix

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/node/executabletest"
)

type newComputer struct {
	home  string
	state string
	tools string
	hub   string
}

func hubWithPrograms(t *testing.T) string {
	t.Helper()
	settings := hubSettings(t, databasetest.New(t).Config().ConnString(), t.TempDir())
	settings.ProgramsDir = programsWithThisOne(t)
	address, _ := startHub(t, settings)
	return address
}

func programsWithThisOne(t *testing.T) string {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(executable)
	if err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	name := "tsyn-" + runtime.GOOS + "-translated-or-not"
	sum := sha256.Sum256(content)
	forProcessor := func(processor string) string {
		return fmt.Sprintf(`{"name":%q,"os":%q,"arch":%q,"sizeBytes":%d,"sha256":%q}`,
			name, runtime.GOOS, processor, len(content), hex.EncodeToString(sum[:]))
	}
	described := fmt.Sprintf(`{"version":"1.2.3","programs":[%s,%s]}`, forProcessor("amd64"), forProcessor("arm64"))
	for file, content := range map[string][]byte{name: content, "programs.json": []byte(described)} {
		if err := os.WriteFile(filepath.Join(directory, file), content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return directory
}

func prepareComputer(t *testing.T, address string) newComputer {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	machine := newComputer{home: filepath.Join(t.TempDir(), "a home"), state: t.TempDir(), tools: t.TempDir(), hub: address}
	if err := os.Mkdir(machine.home, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"launchctl", "systemctl", "loginctl"} {
		script := fmt.Sprintf("#!/bin/sh\n%s=%s exec '%s' %s \"$@\"\n", roleSetting, servicesRole, executable, name)
		if err := executabletest.WriteFile(filepath.Join(machine.tools, name), []byte(script), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		for _, name := range []string{keeperName, processName} {
			if process := runningProcess(machine.state, name); process != 0 {
				_ = syscall.Kill(process, syscall.SIGKILL)
			}
		}
	})
	return machine
}

func (c newComputer) run(t *testing.T, script string) (string, error) {
	t.Helper()
	command := exec.CommandContext(t.Context(), "/bin/sh", "-c", script)
	command.Env = []string{
		"HOME=" + c.home,
		"PATH=" + c.tools + ":/usr/bin:/bin:/usr/sbin:/sbin",
		roleSetting + "=" + programRole,
		stateSetting + "=" + c.state,
		exitAtOnce,
	}
	output, err := command.CombinedOutput()
	return string(output), err
}

func (c newComputer) install(t *testing.T, options string) string {
	t.Helper()
	output, err := c.run(t, "curl -fsSL "+c.hub+"/api/v1/install.sh | sh -s -- "+options)
	if err != nil {
		t.Fatalf("%v\n%s", err, output)
	}
	return output
}

type linkedNode struct {
	OS           string   `json:"os"`
	Capabilities []string `json:"capabilities"`
	Connected    bool     `json:"connected"`
}

func (c newComputer) linkedNodes(t *testing.T) []linkedNode {
	t.Helper()
	body := call(t, http.MethodGet, c.hub+"/api/v1/nodes", "", nil)
	var nodes struct {
		Items []linkedNode `json:"items"`
	}
	if err := json.Unmarshal(body, &nodes); err != nil {
		t.Fatal(err)
	}
	return slices.DeleteFunc(nodes.Items, func(node linkedNode) bool { return !node.Connected })
}

func TestOneCommandLinksANewComputerAndAnotherOneUndoesIt(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	if os.Geteuid() == 0 {
		t.Skip("a node does not run as root")
	}
	laptop := prepareComputer(t, hubWithPrograms(t))

	output := laptop.install(t, "--capabilities wake")
	if !strings.Contains(output, "linked to "+laptop.hub) {
		t.Errorf("the command does not say that it worked:\n%s", output)
	}
	if linked := laptop.linkedNodes(t); len(linked) != 1 || linked[0].OS != runtime.GOOS {
		t.Fatalf("linked = %v", linked)
	}
	first := runningNode(laptop.state)

	laptop.install(t, "")
	second := runningNode(laptop.state)
	if second == 0 || second == first || syscall.Kill(first, 0) == nil {
		t.Fatalf("the node %d was not replaced, now %d runs", first, second)
	}
	if linked := laptop.linkedNodes(t); len(linked) != 1 {
		t.Fatalf("linked = %v", linked)
	}

	if output, err := laptop.run(t, `"$HOME/.local/bin/tsyn" uninstall`); err != nil {
		t.Fatalf("%v\n%s", err, output)
	}
	if process := runningNode(laptop.state); process != 0 {
		t.Errorf("the node %d still runs", process)
	}
	until.True(t, "the hub notices that the node is gone", func() bool { return len(laptop.linkedNodes(t)) == 0 })
	err := filepath.WalkDir(laptop.home, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			t.Errorf("left behind: %s", path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestTheInstallationSaysWhyFilesAreOff(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	if os.Geteuid() == 0 {
		t.Skip("a node does not run as root")
	}
	laptop := prepareComputer(t, hubWithPrograms(t))
	missing := filepath.Join(filepath.Dir(laptop.home), "missing")
	output := laptop.install(t, "--capabilities battery,files --receive-dir '"+missing+"'")
	if !strings.Contains(output, "files is off: ") || !strings.Contains(output, "linked to ") {
		t.Fatalf("the reason is not shown:\n%s", output)
	}

	if err := os.Mkdir(missing, 0o700); err != nil {
		t.Fatal(err)
	}
	if output := laptop.install(t, ""); strings.Contains(output, "files is off") {
		t.Fatalf("the folder is there, but files stay off:\n%s", output)
	}
}

func TestAnotherLevelAndPlaceOfTheLogDoNotLookLikeAFailure(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	if os.Geteuid() == 0 {
		t.Skip("a node does not run as root")
	}
	laptop := prepareComputer(t, hubWithPrograms(t))
	laptop.install(t, "--capabilities wake")
	log := filepath.Join(laptop.home, "a quiet.log")
	change := fmt.Sprintf(`settings=$(find "$HOME" -name node.env) && grep -v TSYN_LOG_FILE "$settings" >"$settings.new" &&
		printf 'TSYN_LOG_LEVEL=error\nTSYN_LOG_FILE=%s\n' >>"$settings.new" && mv "$settings.new" "$settings"`, log)
	if output, err := laptop.run(t, "umask 077; "+change); err != nil {
		t.Fatalf("%v\n%s", err, output)
	}
	if output := laptop.install(t, ""); !strings.Contains(output, "linked to "+laptop.hub) {
		t.Fatalf("the installation does not see the link:\n%s", output)
	}
	if content, err := os.ReadFile(log); err != nil || strings.Contains(string(content), `"level":"DEBUG"`) {
		t.Fatalf("log = %s, %v", content, err)
	}
}

func TestANodeSaysOnceWhyItStopped(t *testing.T) {
	useOwnFolders(t)
	folder := t.TempDir()
	settings, log := filepath.Join(folder, "node.env"), filepath.Join(folder, "node.log")
	const wrong, reason = "TSYN_HUB_URL=ftp://hub.example.ts.net\n", "TSYN_HUB_URL must start with http:// or https://"
	stop := func(content string) string {
		if err := os.WriteFile(settings, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		err := runNode(t.Context(), []string{"--settings", settings}, strings.NewReader(""), io.Discard)
		if err == nil {
			t.Fatal("a node runs with a wrong address")
		}
		return err.Error()
	}
	if told := stop(wrong); !strings.Contains(told, reason) {
		t.Errorf("the node without a log ended with %q", told)
	}
	told := stop(wrong + "TSYN_LOG_FILE=" + log + "\n")
	written, err := os.ReadFile(log)
	if err != nil || strings.Count(string(written), reason) != 1 {
		t.Errorf("log = %q, %v", written, err)
	}
	if strings.Contains(told, reason) || !strings.Contains(told, log) {
		t.Errorf("the node with a log ended with %q", told)
	}
}

func TestAWrongOptionStartsNoNode(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	if os.Geteuid() == 0 {
		t.Skip("a node does not run as root")
	}
	laptop := prepareComputer(t, hubWithPrograms(t))
	output, err := laptop.run(t, "curl -fsSL "+laptop.hub+"/api/v1/install.sh | sh -s -- --capabilities shell")
	if err == nil || !strings.Contains(output, `"shell" is not a capability`) {
		t.Fatalf("a wrong option is accepted: %v\n%s", err, output)
	}
	if runningNode(laptop.state) != 0 {
		t.Error("a node runs without valid settings")
	}
}
