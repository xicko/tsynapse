//go:build unix

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/hub"
	"github.com/xicko/tsynapse/server/internal/node/update"
	"github.com/xicko/tsynapse/server/internal/release"
	"github.com/xicko/tsynapse/server/internal/release/releasetest"
)

const (
	releaseMark    = "\ntsyn-test-release:"
	largestRelease = 512
)

type pretendedRelease struct {
	Release  string `json:"release"`
	BuiltAt  int64  `json:"builtAt"`
	IsBroken bool   `json:"isBroken"`
}

func becomeTheRelease() {
	pretended, err := pretendedByThisProgram()
	if err != nil {
		panic(err)
	}
	if pretended.Release == "" {
		return
	}
	if pretended.IsBroken && slices.Contains(os.Args, update.TrialOption) {
		panic("this release is broken")
	}
	thisProgram = identityOfProgram{release: pretended.Release, builtAt: pretended.BuiltAt}
	updatePace = update.Pace{
		Idle: time.Minute, Look: 100 * time.Millisecond, FirstRetry: 200 * time.Millisecond, LastRetry: time.Second,
		AfterTrial: 200 * time.Millisecond, Farewell: 100 * time.Millisecond, Answer: time.Minute,
		Trial: update.TrialPace{Starts: 2, Proven: time.Second, Patience: time.Minute, Probe: 200 * time.Millisecond, Pause: 100 * time.Millisecond, Leaving: 20 * time.Second},
	}
}

func pretendedByThisProgram() (pretendedRelease, error) {
	var pretended pretendedRelease
	executable, err := os.Executable()
	if err != nil {
		return pretended, err
	}
	file, err := os.Open(executable)
	if err != nil {
		return pretended, err
	}
	defer file.Close()
	if _, err := file.Seek(-largestRelease, io.SeekEnd); err != nil {
		return pretended, err
	}
	end, err := io.ReadAll(file)
	if err != nil {
		return pretended, err
	}
	_, described, isPretended := bytes.Cut(end, []byte(releaseMark))
	if !isPretended {
		return pretended, nil
	}
	return pretended, json.Unmarshal(described, &pretended)
}

func publish(t *testing.T, key releasetest.Key, pretended pretendedRelease, lists ...release.Signed) (directory string) {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(executable)
	if err != nil {
		t.Fatal(err)
	}
	mark, err := json.Marshal(pretended)
	if err != nil {
		t.Fatal(err)
	}
	content = append(append(content, releaseMark...), mark...)
	sum := sha256.Sum256(content)
	described := release.Release{Version: pretended.Release, BuiltAt: pretended.BuiltAt}
	for _, processor := range []string{"amd64", "arm64"} {
		described.Programs = append(described.Programs, release.Program{
			Name: "tsyn-" + runtime.GOOS + "-this", OS: runtime.GOOS, Arch: processor, SizeBytes: int64(len(content)), SHA256: hex.EncodeToString(sum[:]),
		})
	}
	list, err := json.Marshal(struct {
		Version   string            `json:"version"`
		Programs  []release.Program `json:"programs"`
		PublicKey string            `json:"publicKey"`
		Keys      []release.Signed  `json:"keys,omitempty"`
		release.Signed
	}{pretended.Release, described.Programs, key.Public, lists, key.Sign(t, described)})
	if err != nil {
		t.Fatal(err)
	}
	directory = t.TempDir()
	for name, content := range map[string][]byte{described.Programs[0].Name: content, "programs.json": list} {
		if err := os.WriteFile(filepath.Join(directory, name), content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return directory
}

func startHubProgram(t *testing.T, settings config.Hub) (stop func()) {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	stop = startProgram(t, io.Discard, append(environmentOf(settings), "HOME="+t.TempDir()), executable, "hub")
	until.True(t, "the hub is ready", func() bool { return hub.CheckReady(t.Context(), settings) == nil })
	return stop
}

func environmentOf(settings config.Hub) []string {
	return []string{
		"TSYN_ENV=" + string(settings.Environment), "TSYN_LISTEN=" + settings.Listen, "TSYN_DATABASE_URL=" + settings.DatabaseURL,
		"TSYN_FILES_DIR=" + settings.FilesDir, "TSYN_PROGRAMS_DIR=" + settings.ProgramsDir, "TSYN_TAILSCALE_SOCKET=" + settings.TailscaleSocket,
	}
}

func startProgram(t *testing.T, output io.Writer, environment []string, executable string, arguments ...string) (stop func()) {
	t.Helper()
	ctx, kill := context.WithCancel(context.Background())
	running := exec.CommandContext(ctx, executable, arguments...)
	running.Env = slices.Concat(environment, []string{"PATH=/usr/bin:/bin", roleSetting + "=" + programRole, exitAtOnce})
	running.Stdout, running.Stderr = output, output
	if err := running.Start(); err != nil {
		t.Fatal(err)
	}
	stop = sync.OnceFunc(func() {
		_ = running.Process.Signal(syscall.SIGTERM)
		timer := time.AfterFunc(patience, kill)
		defer timer.Stop()
		_ = running.Wait()
		kill()
	})
	t.Cleanup(stop)
	return stop
}

type followingNode struct {
	ID        string `json:"id"`
	Version   string `json:"version"`
	Connected bool   `json:"connected"`
	Update    struct {
		State  string `json:"state"`
		Reason string `json:"reason"`
	} `json:"update"`
}

func (c newComputer) waitForNode(t *testing.T, version, state, reason string) {
	t.Helper()
	var last followingNode
	for deadline := time.Now().Add(patience); time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) {
		var nodes struct {
			Items []followingNode `json:"items"`
		}
		if err := json.Unmarshal(call(t, http.MethodGet, c.hub+"/api/v1/nodes", "", nil), &nodes); err != nil {
			t.Fatal(err)
		}
		if len(nodes.Items) != 1 {
			t.Fatalf("the hub lists %+v", nodes.Items)
		}
		last = nodes.Items[0]
		if last.Connected && last.Version == version && last.Update.State == state && strings.Contains(last.Update.Reason, reason) {
			return
		}
	}
	log, _ := c.run(t, `find "$HOME" -name node.log -exec cat {} +`)
	t.Fatalf("the node is %+v, want %s and %s because of %q\n%s", last, version, state, reason, log)
}

func (c newComputer) wantInstalled(t *testing.T, version string) {
	t.Helper()
	output, err := c.run(t, `"$HOME/.local/bin/tsyn" version`)
	if err != nil || strings.TrimSpace(output) != version {
		t.Fatalf("installed is %s, %v, want %s", output, err, version)
	}
}

func TestAnInstalledComputerFollowsItsHubAndGoesBackWithIt(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	if os.Geteuid() == 0 {
		t.Skip("a node does not run as root")
	}
	const first, second, broken, foreign, moved = "2026-12-01-aaaaaaaaaaaa", "2026-12-02-bbbbbbbbbbbb", "2026-12-03-cccccccccccc", "2026-12-04-dddddddddddd", "2026-12-05-eeeeeeeeeeee"
	key, nextKey := releasetest.NewKey(t), releasetest.NewKey(t)
	settings := hubSettings(t, databasetest.New(t).Config().ConnString(), t.TempDir())
	releases := map[string]string{
		first:   publish(t, key, pretendedRelease{Release: first, BuiltAt: 1}),
		second:  publish(t, key, pretendedRelease{Release: second, BuiltAt: 2}),
		broken:  publish(t, key, pretendedRelease{Release: broken, BuiltAt: 3, IsBroken: true}),
		foreign: publish(t, releasetest.NewKey(t), pretendedRelease{Release: foreign, BuiltAt: 4}),
		moved:   publish(t, nextKey, pretendedRelease{Release: moved, BuiltAt: 5}, key.SignKeys(t, 1, key, nextKey), nextKey.SignKeys(t, 2, nextKey)),
	}
	stop := func() {}
	hubBecomes := func(version string) (address string) {
		stop()
		settings.ProgramsDir = releases[version]
		stop = startHubProgram(t, settings)
		return "http://" + settings.Listen
	}

	laptop := prepareComputer(t, hubBecomes(first))
	laptop.install(t, "--capabilities wake")
	laptop.waitForNode(t, first, "current", "")

	hubBecomes(second)
	laptop.waitForNode(t, second, "current", "")
	laptop.wantInstalled(t, second)

	hubBecomes(first)
	laptop.waitForNode(t, first, "current", "")
	laptop.wantInstalled(t, first)

	for version, want := range map[string][2]string{
		foreign: {"manual", "not signed with a key"},
		broken:  {"failed", "panic: this release is broken"},
	} {
		hubBecomes(version)
		laptop.waitForNode(t, first, want[0], want[1])
		laptop.wantInstalled(t, first)
	}

	hubBecomes(moved)
	laptop.waitForNode(t, moved, "current", "")
	laptop.wantInstalled(t, moved)

	if output, err := laptop.run(t, `"$HOME/.local/bin/tsyn" uninstall && find "$HOME" -type f`); err != nil || strings.Contains(output, laptop.home+"/") {
		t.Fatalf("left behind: %v\n%s", err, output)
	}
	if process := runningNode(laptop.state); process != 0 {
		t.Fatal(fmt.Errorf("the node %d still runs", process))
	}
}
