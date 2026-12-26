//go:build linux

package simulated

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node/adb/adbtest"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/node/simulated/dockertest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	first  = "0197a000-0000-7000-8000-000000000001"
	second = "0197a000-0000-7000-8000-000000000002"
)

type bench struct {
	t       *testing.T
	phones  *Phones
	docker  *dockertest.Docker
	phone   *adbtest.Phone
	servers atomic.Int32
}

func newBench(t *testing.T) *bench {
	t.Helper()
	b := &bench{t: t, docker: dockertest.New(t), phone: adbtest.New(t)}
	b.phone.List("172.30.0.2:5555 device")
	b.phone.Screen(1080, 2400)
	b.phones = New(config.Node{ADBPath: b.phone.Path, StateDir: t.TempDir()}, slog.New(slog.DiscardHandler))
	b.phones.docker = docker{find: func(context.Context) (string, error) { return b.docker.Path, nil }}
	b.phones.hold = func(context.Context) (string, func(), error) {
		b.servers.Add(1)
		return "localfilesystem:/nowhere", func() { b.servers.Add(-1) }, nil
	}
	b.phones.hasMemory = func(context.Context) bool { return true }
	t.Cleanup(b.phones.Close)
	return b
}

func (b *bench) build(libraries ...string) []byte {
	b.t.Helper()
	parts := map[string][]byte{"AndroidManifest.xml": []byte("manifest")}
	for _, library := range libraries {
		parts["lib/"+library+"/libapp.so"] = []byte(library)
	}
	return agenttest.Pack(b.t, filepath.Join(b.t.TempDir(), "app.apk"), parts)
}

func (b *bench) install(phoneID string, build []byte) (nodelink.AgentSimulatedInstalled, error) {
	return b.phones.Install(b.t.Context(), phoneID, bytes.NewReader(build))
}

func (b *bench) wantRefusal(err error, part string) {
	b.t.Helper()
	if err == nil || !strings.Contains(err.Error(), part) {
		b.t.Fatalf("got %v, want %q", err, part)
	}
}

func TestABuildStartsASimulatedPhoneAndTheNextOneGoesOverIt(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	one, two := b.build(), b.build("x86_64", "arm64-v8a")
	installed, err := b.install(first, one)
	if err != nil || installed.HasEnded || installed.Problem != "" || installed.Computer != "172.30.0.1" {
		t.Fatalf("Install() = %+v, %v", installed, err)
	}
	if b.docker.Read("started") != string(one) {
		t.Fatal("the phone started another build")
	}
	runs := b.docker.Calls("run")
	for _, limit := range []string{"--network tsynapse-phones", "--memory 1610612736 --memory-swap 1610612736", "--cap-drop ALL", "no-new-privileges", "--pids-limit 1024", "--pull never", ":/build:ro", "@sha256:"} {
		if len(runs) != 1 || !strings.Contains(runs[0], limit) {
			t.Fatalf("docker ran %q, want %q in it", runs, limit)
		}
	}
	if installed, err := b.install(first, two); err != nil || installed.Problem != "" {
		t.Fatalf("Install() = %+v, %v", installed, err)
	}
	if len(b.docker.Calls("run")) != 1 || b.phone.Read("app") != string(two) {
		t.Fatal("the second build did not go over the first")
	}
	if _, err := b.phones.Look(t.Context(), first, 1200); err != nil {
		t.Fatal(err)
	}
	_, err = b.phones.Look(t.Context(), second, 1200)
	b.wantRefusal(err, "install_app")

	b.phones.End(first)
	if b.docker.Running() != 0 || b.servers.Load() != 0 {
		t.Fatalf("%d phones and %d adb servers stay", b.docker.Running(), b.servers.Load())
	}
	if left, err := os.ReadDir(b.phones.folder); err != nil || len(left) != 0 {
		t.Fatalf("on the disk stay %v, %v", left, err)
	}
}

func TestTheScreenIsReadWithoutTheHelper(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	if _, err := b.install(first, b.build()); err != nil {
		t.Fatal(err)
	}
	b.phone.Dump(`<node class="android.widget.FrameLayout" package="com.example.shop" checkable="false" checked="false" enabled="true" bounds="[0,0][1080,2400]">` +
		`<node class="android.widget.EditText" text="tea" content-desc="Search" checkable="false" checked="false" clickable="true" enabled="true" bounds="[40,500][1040,600]" />` +
		`<node class="android.widget.Switch" content-desc="News" checkable="true" checked="false" clickable="true" enabled="true" bounds="[40,800][1040,900]" />` +
		`<node class="android.widget.Button" text="Pay" checkable="false" checked="false" clickable="true" enabled="true" bounds="[40,1000][1040,1100]" />` +
		`<node class="android.widget.ScrollView" scrollable="true" checkable="false" checked="false" enabled="true" bounds="[0,1200][1080,2400]">` +
		`<node class="android.widget.TextView" text="Scrolled away" checkable="false" checked="false" enabled="true" bounds="[40,1000][1040,1190]" />` +
		`<node class="android.widget.TextView" text="In sight" checkable="false" checked="false" enabled="true" bounds="[40,1150][1040,1300]" /></node></node>`)
	seen, err := b.phones.Look(t.Context(), first, 1200)
	if err != nil || seen.Unreadable || seen.App != "com.example.shop" {
		t.Fatalf("Look() = %+v, %v", seen, err)
	}
	var told []string
	for _, element := range seen.Elements {
		told = append(told, strings.TrimSpace(element.Kind+" "+element.Label+" "+element.Value+" "+strings.Join(element.States, ",")))
	}
	if want := []string{"field Search tea", "switch News  off", "button Pay", "list", "text In sight"}; !slices.Equal(told, want) {
		t.Fatalf("on the screen are %q, want %q", told, want)
	}
	if calls := b.phone.Read("calls"); strings.Contains(calls, "am instrument") {
		t.Fatal("the helper ran, and its threads stay in a simulated phone")
	}
}

func TestOnlyAnAppThatWaitsGetsAFile(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	if _, err := b.install(first, b.build()); err != nil {
		t.Fatal(err)
	}
	waits := "[apksim] file picker waiting (image/*): answer with `pick FILE...` or `pick cancel`\n"
	for said, wants := range map[string]bool{
		"":                                      false,
		"I/App: [apksim] file picker waiting\n": false,
		waits:                                   true,
		waits + "[apksim] control 10:00:00 shot --display 1.png\n": true,
		waits + "[apksim] control 10:00:00 pick cancel\n":          false,
		waits + "[apksim] control 10:00:00 pick cancel\n" + waits:  true,
	} {
		b.docker.Set("log", said)
		if seen, err := b.phones.Look(t.Context(), first, 1200); err != nil || seen.WantsFile != wants {
			t.Fatalf("after %q the app waits: %t, %v, want %t", said, seen.WantsFile, err, wants)
		}
	}

	b.docker.Set("log", "")
	_, err := b.phones.Pick(t.Context(), first, "photo.png", strings.NewReader("a photo"))
	b.wantRefusal(err, "waits for a file")
	if b.phone.Read("pushed") != "" {
		t.Fatal("a file went to a phone on which nothing waits")
	}
	b.docker.Set("log", waits)
	if done, err := b.phones.Pick(t.Context(), first, "my 'best' photo.png", strings.NewReader("a photo")); err != nil || done.IsRefused {
		t.Fatalf("Pick() = %+v, %v", done, err)
	}
	if done, err := b.phones.PickNothing(t.Context(), first); err != nil || done.IsRefused {
		t.Fatalf("PickNothing() = %+v, %v", done, err)
	}
	if content, answers := b.phone.Read("pushed"), b.phone.Read("simulator"); content != "a photo" || answers != "pick /sdcard/Download/my__best__photo.png\npick cancel\n" {
		t.Fatalf("the phone got %q and the answers %q", content, answers)
	}
	b.phone.RefuseAnswers("no picker is waiting")
	if done, err := b.phones.Pick(t.Context(), first, "photo.png", strings.NewReader("a photo")); err != nil || !done.IsRefused {
		t.Fatalf("Pick() that the phone refuses = %+v, %v", done, err)
	}
	if left, err := os.ReadDir(filepath.Join(b.phones.folder, first)); err != nil || len(left) != 1 {
		t.Fatalf("beside the build stay %v, %v", left, err)
	}
}

func TestOnlyAnAppThatAsksGetsAPermission(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	if _, err := b.install(first, b.build()); err != nil {
		t.Fatal(err)
	}
	asks := "[apksim] permission request waiting: POST_NOTIFICATIONS (answer with the control command `permission allow` or `permission deny`)\n"
	for said, wanted := range map[string]string{
		"":   "",
		asks: "POST_NOTIFICATIONS",
		"[apksim] permission request waiting: \x1b[31m\n":                                                                             unnamedPermission,
		asks + "[apksim] control 10:00:00 permission deny\n":                                                                          "",
		asks + "[apksim] control 10:00:00 permission deny\n" + strings.Replace(asks, "POST_NOTIFICATIONS", "CAMERA, RECORD_AUDIO", 1): "CAMERA, RECORD_AUDIO",
	} {
		b.docker.Set("log", said)
		if seen, err := b.phones.Look(t.Context(), first, 1200); err != nil || seen.Permission != wanted {
			t.Fatalf("after %q the app asks for %q, %v, want %q", said, seen.Permission, err, wanted)
		}
	}

	b.docker.Set("log", "")
	_, err := b.phones.Permit(t.Context(), first, true)
	b.wantRefusal(err, "asks for a permission")
	b.docker.Set("log", asks)
	for _, allows := range []bool{true, false} {
		if done, err := b.phones.Permit(t.Context(), first, allows); err != nil || done.IsRefused {
			t.Fatalf("Permit(%t) = %+v, %v", allows, done, err)
		}
	}
	b.phone.RefuseAnswers("no permission request is waiting")
	if done, err := b.phones.Permit(t.Context(), first, true); err != nil || !done.IsRefused {
		t.Fatalf("Permit() that the phone refuses = %+v, %v", done, err)
	}
	if answers := b.phone.Read("simulator"); answers != "permission allow\npermission deny\npermission allow\n" {
		t.Fatalf("the phone got the answers %q", answers)
	}
}

func TestABuildThatCannotRunIsRefused(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	_, err := b.install(first, b.build("riscv64", "armeabi-v7a"))
	b.wantRefusal(err, "needs "+processorNames[runtime.GOARCH])
	_, err = b.install(first, []byte("no archive"))
	b.wantRefusal(err, "not an APK")
	b.phones.hasMemory = func(context.Context) bool { return false }
	_, err = b.install(first, b.build())
	b.wantRefusal(err, "free memory")
	if len(b.docker.Calls("run")) != 0 || len(b.phones.phones) != 0 {
		t.Fatal("a refused build left something")
	}
}

func TestALongLogComesWithItsEnd(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	if _, err := b.install(first, b.build()); err != nil {
		t.Fatal(err)
	}
	b.docker.Set("log", "the first line\n"+strings.Repeat("a long line of the log\n", 1<<18)+"the last line\n")
	text, err := b.phones.Log(t.Context(), first, 500)
	if err != nil || len(text) > longestLog || !strings.HasSuffix(text, "log\nthe last line\n") {
		t.Fatalf("Log() gave %d bytes, %v", len(text), err)
	}
}

func TestAnAppThatEndsAtItsStartKeepsItsLog(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.docker.Set("crash", "")
	if installed, err := b.install(first, b.build()); err != nil || !installed.HasEnded {
		t.Fatalf("Install() = %+v, %v", installed, err)
	}
	if text, err := b.phones.Log(t.Context(), first, 20); err != nil || !strings.Contains(text, "FATAL EXCEPTION") {
		t.Fatalf("Log() = %q, %v", text, err)
	}
	_, err := b.phones.Look(t.Context(), first, 1200)
	b.wantRefusal(err, "read_app_log")
	b.docker.Clear("crash")
	if installed, err := b.install(first, b.build()); err != nil || installed.HasEnded {
		t.Fatalf("Install() after a crash = %+v, %v", installed, err)
	}
}

func TestOnlySoManyPhonesRunAndNobodyForgetsThem(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.docker.Set("left", "abc123\ndef456\n")
	for range 2 {
		if !b.phones.AreOffered(t.Context()) {
			t.Fatal("simulated phones are not offered")
		}
	}
	if removed := b.docker.Calls("rm"); !slices.Equal(removed, []string{"rm --force --volumes abc123 def456"}) {
		t.Fatalf("of an earlier run was removed %q", removed)
	}
	for index := range mostPhones {
		if _, err := b.install(strings.Replace(first, "1", string(rune('a'+index)), 1), b.build()); err != nil {
			t.Fatal(err)
		}
	}
	_, err := b.install(second, b.build())
	b.wantRefusal(err, "already run")
	b.phones.mutex.Lock()
	for _, held := range b.phones.phones {
		held.idle.Reset(time.Millisecond)
	}
	b.phones.mutex.Unlock()
	until.True(t, "phones that nobody uses end", func() bool { return b.docker.Running() == 0 && b.servers.Load() == 0 })
	b.docker.Set("no-image", "")
	if b.phones.AreOffered(t.Context()) {
		t.Fatal("simulated phones are offered without their image")
	}
}

func TestTheEndOfTheNodeWaitsForPhonesThatAreEnding(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	for _, phoneID := range []string{first, second} {
		if _, err := b.install(phoneID, b.build()); err != nil {
			t.Fatal(err)
		}
	}
	go b.phones.End(first)
	b.phones.Close()
	if b.docker.Running() != 0 || b.servers.Load() != 0 {
		t.Fatalf("%d phones and %d adb servers stay", b.docker.Running(), b.servers.Load())
	}
	_, err := b.install(first, b.build())
	b.wantRefusal(err, "no build runs")
}

func TestOnlyInputReachesTheShellOfASimulatedPhone(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		command []string
		want    string
	}{
		"a tap":              {[]string{"input", "tap", "1", "2"}, "'input' 'tap' '1' '2'"},
		"a text with quotes": {[]string{"input", "text", `it's $(id); "x"`}, `'input' 'text' 'it'\''s $(id); "x"'`},
		"another program":    {[]string{"pm", "uninstall", "com.example.shop"}, ""},
		"a second line":      {[]string{"input", "text", "a\nreboot"}, ""},
		"nothing":            {nil, ""},
	} {
		got, err := lineOf(test.command)
		if got != test.want || (err == nil) != (test.want != "") {
			t.Errorf("%s: lineOf(%q) = %q, %v", name, test.command, got, err)
		}
	}
}
