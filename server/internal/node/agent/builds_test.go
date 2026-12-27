//go:build darwin || linux

package agent

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func resolvedFolder(t *testing.T) string {
	t.Helper()
	folder, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return folder
}

func TestOnlyABuildInsideTheFoldersOfAgentsIsSent(t *testing.T) {
	t.Parallel()
	project, others, outside := resolvedFolder(t), resolvedFolder(t), resolvedFolder(t)
	want := agenttest.Build(t, filepath.Join(project, "out", "app.apk"))
	agenttest.Build(t, filepath.Join(others, "app.apk"))
	agenttest.Build(t, filepath.Join(outside, "app.apk"))
	agenttest.Build(t, filepath.Join(outside, "folder", "app.apk"))
	agenttest.Pack(t, filepath.Join(project, "app.aab"), map[string][]byte{"base/manifest/AndroidManifest.xml": []byte("manifest")})
	for name, target := range map[string]string{
		"inside.apk": filepath.Join(project, "out", "app.apk"),
		"away.apk":   filepath.Join(outside, "app.apk"),
		"away":       filepath.Join(outside, "folder"),
		"gone.apk":   filepath.Join(project, "nothing"),
	} {
		if err := os.Symlink(target, filepath.Join(project, name)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(project, "notes.apk"), []byte("only text"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(filepath.Join(project, "pipe.apk"), 0o600); err != nil {
		t.Fatal(err)
	}
	huge := filepath.Join(project, "huge.apk")
	agenttest.Build(t, huge)
	if err := os.Truncate(huge, nodelink.LargestBuild+1); err != nil {
		t.Fatal(err)
	}
	folders := []string{others, project}
	for file, refusal := range map[string]error{
		"out/app.apk":                               nil,
		"inside.apk":                                nil,
		filepath.Join(project, "out/app.apk"):       nil,
		filepath.Join(others, "app.apk"):            nil,
		filepath.Join(outside, "app.apk"):           errFileOutside,
		"../" + filepath.Base(outside) + "/app.apk": errFileOutside,
		"away.apk":     errFileOutside,
		"away/app.apk": errFileOutside,
		"gone.apk":     errNoFile,
		"nothing.apk":  errNoFile,
		"out":          errNoFile,
		"pipe.apk":     errNoFile,
		"notes.apk":    errNotABuild,
		"app.aab":      errNotABuild,
		"huge.apk":     errBuildTooBig,
	} {
		build, size, err := openBuild(folders, project, file)
		if !errors.Is(err, refusal) {
			t.Errorf("openBuild(%q) = %v, want %v", file, err, refusal)
		}
		if err != nil {
			continue
		}
		content, err := io.ReadAll(build)
		if err != nil || int64(len(content)) != size {
			t.Errorf("openBuild(%q) gave %d of %d bytes, %v", file, len(content), size, err)
		}
		if filepath.Dir(file) != others && !bytes.Equal(content, want) {
			t.Errorf("openBuild(%q) gave another file", file)
		}
		_ = build.Close()
	}
}

func TestASimulatedPhoneTakesOnlyABuildOfItsAgent(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder, outside := b.computer.Folder("app"), resolvedFolder(t)
	for _, directory := range []string{folder, outside} {
		agenttest.Pack(t, filepath.Join(directory, "app.apk"), map[string][]byte{manifestOfApp: []byte("manifest"), "lib/mips/app.so": []byte("code")})
	}
	sessionID := b.start(b.request("claude", folder, "say ready"))
	b.waitForState(sessionID, stateIdle)
	for name, test := range map[string]struct {
		file    string
		run     int64
		refusal string
	}{
		"its own build":   {"app.apk", 1, "libraries only for mips"},
		"a file outside":  {filepath.Join(outside, "app.apk"), 1, errFileOutside.Message},
		"an earlier run":  {"app.apk", 0, errNotRunning.Message},
		"no file":         {"gone.apk", 1, errNoFile.Message},
		"an empty choice": {"", 1, errBadPath.Message},
	} {
		asked := nodelink.AgentSimulatedInstallHere{PhoneID: uuid.NewString(), SessionID: sessionID, Run: test.run, File: test.file}
		if err := b.call(nodelink.MethodAgentInstallHere, asked, nil); err == nil || !strings.Contains(err.Error(), test.refusal) {
			t.Errorf("%s: %v, want %q", name, err, test.refusal)
		}
	}
}
