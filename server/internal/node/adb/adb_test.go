//go:build unix

package adb

import (
	"context"
	"encoding/json"
	"log/slog"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node/adb/adbtest"
	"github.com/xicko/tsynapse/server/internal/node/adb/cables"
	"github.com/xicko/tsynapse/server/internal/node/adb/usual"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const phoneSerial = "100.64.0.7:5555"

func newExecutor(t *testing.T, path string) *Executor {
	t.Helper()
	executor := New(config.Node{ADBPath: path}, slog.New(slog.DiscardHandler))
	executor.cables = cables.New("", usual.At("127.0.0.1:1"), executor.Program)
	t.Cleanup(executor.Close)
	return executor
}

func call[Result any](ctx context.Context, t *testing.T, executor *Executor, method string, parameters any) (Result, error) {
	t.Helper()
	body, err := json.Marshal(parameters)
	if err != nil {
		t.Fatal(err)
	}
	var typed Result
	answer, err := executor.Handlers(nil)[method](ctx, body, nil)
	if err != nil {
		return typed, err
	}
	typed, matches := answer.(Result)
	if !matches {
		t.Fatalf("%s answered %T", method, answer)
	}
	return typed, nil
}

func shell(ctx context.Context, t *testing.T, phone *adbtest.Phone, request nodelink.ADBRun) (nodelink.ADBResult, error) {
	t.Helper()
	request.Serial = phoneSerial
	return call[nodelink.ADBResult](ctx, t, newExecutor(t, phone.Path), nodelink.MethodADBRun, request)
}

func TestAvailableNeedsTheBinary(t *testing.T) {
	t.Parallel()
	if err := newExecutor(t, adbtest.New(t).Path).Available(t.Context()); err != nil {
		t.Fatalf("Available() = %v", err)
	}
	if err := newExecutor(t, t.TempDir()+"/adb").Available(t.Context()); err == nil || !strings.Contains(err.Error(), "TSYN_ADB_PATH") {
		t.Fatalf("Available() = %v, want an error that names the setting", err)
	}
}

func TestRunPassesArgumentsOutputAndExitCode(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	result, err := shell(t.Context(), t, phone, nodelink.ADBRun{Arguments: []string{"shell", "echo out; echo err >&2; exit 7"}})
	if err != nil {
		t.Fatal(err)
	}
	if want := (nodelink.ADBResult{ExitCode: 7, Output: "out\nerr\n"}); result != want {
		t.Fatalf("result = %+v, want %+v", result, want)
	}
	if got := phone.Calls(); !slices.Equal(got, []string{"-s " + phoneSerial + " shell echo out; echo err >&2; exit 7"}) {
		t.Fatalf("adb was called with %q", got)
	}
}

func TestRunNeverStartsAShellOnTheNode(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	result, err := shell(t.Context(), t, phone, nodelink.ADBRun{Arguments: []string{"uninstall", "a; touch $FAKE", "`id`", "$(id)"}})
	if err != nil || result.ExitCode != 1 {
		t.Fatalf("result = %+v, %v", result, err)
	}
	if got := phone.Calls(); len(got) != 1 || !strings.HasSuffix(got[0], "uninstall a; touch $FAKE `id` $(id)") {
		t.Fatalf("adb was called with %q", got)
	}
}

func TestRunPassesInputAndClosesIt(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	for _, input := range []string{"", "one\ntwo"} {
		result, err := shell(t.Context(), t, phone, nodelink.ADBRun{Arguments: []string{"shell", "cat"}, Input: input})
		if err != nil || result.Output != input || result.Truncated {
			t.Fatalf("cat answered %+v, %v, want %q", result, err, input)
		}
	}
	if calls := strings.Join(phone.Calls(), "\n"); strings.Contains(calls, "one") {
		t.Fatalf("the input is in the arguments: %q", calls)
	}
}

func TestRunRefusesRequestsThatReachTheNode(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	executor := newExecutor(t, phone.Path)
	for name, request := range map[string]nodelink.ADBRun{
		"node command":     {Serial: phoneSerial, Arguments: []string{"kill-server"}},
		"node file":        {Serial: phoneSerial, Arguments: []string{"pull", "/sdcard/a", "/tmp/a"}},
		"option":           {Serial: phoneSerial, Arguments: []string{"-s", "other", "shell"}},
		"no arguments":     {Serial: phoneSerial},
		"no serial":        {Arguments: []string{"shell"}},
		"option as serial": {Serial: "-a", Arguments: []string{"shell"}},
		"zero byte serial": {Serial: "a\x00", Arguments: []string{"shell"}},
		"negative timeout": {Serial: phoneSerial, Arguments: []string{"shell"}, TimeoutMS: -1},
	} {
		if _, err := call[nodelink.ADBResult](t.Context(), t, executor, nodelink.MethodADBRun, request); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Errorf("%s: error = %v, want invalid", name, err)
		}
	}
	for _, method := range []string{nodelink.MethodADBRun, nodelink.MethodADBConnect} {
		if _, err := executor.Handlers(nil)[method](t.Context(), json.RawMessage(`{"serial":5}`), nil); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Errorf("%s: error = %v, want invalid", method, err)
		}
	}
	if calls := phone.Calls(); len(calls) != 0 {
		t.Fatalf("adb ran %q", calls)
	}
}

func TestRunKeepsTheOutputWhenItsTimeIsOver(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	started := time.Now()
	result, err := shell(t.Context(), t, phone, nodelink.ADBRun{Arguments: []string{"shell", "echo first; echo second; /bin/sleep 60"}, TimeoutMS: 5000})
	if err != nil || !result.TimedOut || result.Output != "first\nsecond\n" || result.ExitCode == 0 {
		t.Fatalf("result = %+v, %v, want the output until the end of the time", result, err)
	}
	if elapsed := time.Since(started); elapsed > 20*time.Second {
		t.Fatalf("the timeout took %s", elapsed)
	}
}

func TestTimeoutsAreBounded(t *testing.T) {
	t.Parallel()
	for milliseconds, want := range map[int64]time.Duration{
		0:                   30 * time.Second,
		1:                   time.Millisecond,
		299_999:             299_999 * time.Millisecond,
		300_000:             5 * time.Minute,
		3_600_000:           5 * time.Minute,
		9223372036854775807: 5 * time.Minute,
	} {
		if got := timeoutFor(milliseconds); got != want {
			t.Errorf("timeoutFor(%d) = %s, want %s", milliseconds, got, want)
		}
	}
}

func TestCancellingKillsTheWholeProcessGroup(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	ctx, cancel := context.WithCancel(t.Context())
	failed := make(chan error, 1)
	go func() {
		_, err := shell(ctx, t, phone, nodelink.ADBRun{Arguments: []string{"shell", `/bin/sleep 60 & echo $! >"$FAKE_PHONE/child.new"; mv "$FAKE_PHONE/child.new" "$FAKE_PHONE/child"; wait`}})
		failed <- err
	}()
	child := waitForChild(t, phone)
	cancel()
	if err := <-failed; err == nil || nodelink.HasCode(err, nodelink.CodeInternal) || ctx.Err() == nil {
		t.Fatalf("error = %v, want a cancellation", err)
	}
	waitUntil(t, "the child process ends", func() bool { return syscall.Kill(child, 0) != nil })
}

func TestAChildThatKeepsThePipeOpenDoesNotBlockTheAnswer(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	started := time.Now()
	result, err := shell(t.Context(), t, phone, nodelink.ADBRun{Arguments: []string{"shell", `/bin/sleep 60 & echo $! >"$FAKE_PHONE/child"; echo done`}})
	child := waitForChild(t, phone)
	t.Cleanup(func() { _ = syscall.Kill(child, syscall.SIGKILL) })
	if err != nil || result.Output != "done\n" || result.ExitCode != 0 {
		t.Fatalf("result = %+v, %v", result, err)
	}
	if elapsed := time.Since(started); elapsed > 20*time.Second {
		t.Fatalf("the answer took %s", elapsed)
	}
}

func waitForChild(t *testing.T, phone *adbtest.Phone) int {
	t.Helper()
	waitUntil(t, "the child process starts", func() bool { return phone.Read("child") != "" })
	child, err := strconv.Atoi(strings.TrimSpace(phone.Read("child")))
	if err != nil {
		t.Fatal(err)
	}
	return child
}

func waitUntil(t *testing.T, what string, done func() bool) {
	t.Helper()
	deadline := time.Now().Add(time.Minute)
	for !done() {
		if time.Now().After(deadline) {
			t.Fatalf("waited too long until %s", what)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestDevicesAreParsed(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	phone.List(
		"100.64.0.7:5555        device product:seven model:Sample_7 device:seven transport_id:1",
		"[fd7a::7]:5555         offline transport_id:2",
		"0123456789ABCDEF       unauthorized usb:1-1 transport_id:3",
		"FEDCBA                 no permissions (missing udev rules? user is in the plugdev group); see [http://example.com] usb:1-2 transport_id:4",
		"adb-SAMPLE-abc (2)._adb-tls-connect._tcp device product:six model:Sample_6 device:six transport_id:5",
		"0123456789ABCDEF       device usb:1-1 product:six model:Sample_6 device:six transport_id:6",
		"FEDCBA9876543210       device product:six model:Sample_6 device:six transport_id:7",
		"emulator-5554          device product:sdk model:sdk device:emu transport_id:8",
	)
	executor := newExecutor(t, phone.Path)
	if _, err := call[nodelink.ADBDevice](t.Context(), t, executor, nodelink.MethodADBConnect, nodelink.ADBConnect{Serial: phoneSerial}); err != nil {
		t.Fatal(err)
	}
	listed, err := call[nodelink.ADBDevices](t.Context(), t, executor, nodelink.MethodADBDevices, struct{}{})
	if err != nil {
		t.Fatal(err)
	}
	want := []nodelink.ADBDevice{
		{Serial: "100.64.0.7:5555", State: "device", Model: "Sample 7"},
		{Serial: "[fd7a::7]:5555", State: "offline"},
		{Serial: "0123456789ABCDEF", State: "unauthorized", Cable: "3"},
		{Serial: "FEDCBA", State: "no permissions", Cable: "4"},
		{Serial: "adb-SAMPLE-abc (2)._adb-tls-connect._tcp", State: "device", Model: "Example Phone"},
		{Serial: "0123456789ABCDEF", State: "device", Model: "Example Phone", Cable: "6"},
		{Serial: "FEDCBA9876543210", State: "device", Model: "Example Phone", Cable: "7"},
		{Serial: "emulator-5554", State: "device", Model: "sdk"},
	}
	if !reflect.DeepEqual(listed.Devices, want) {
		t.Fatalf("devices = %+v, want %+v", listed.Devices, want)
	}
}

func TestNoDevicesIsAnEmptyList(t *testing.T) {
	t.Parallel()
	listed, err := call[nodelink.ADBDevices](t.Context(), t, newExecutor(t, adbtest.New(t).Path), nodelink.MethodADBDevices, struct{}{})
	if err != nil || listed.Devices == nil || len(listed.Devices) != 0 {
		t.Fatalf("devices = %+v, %v", listed.Devices, err)
	}
}

func connect(t *testing.T, phone *adbtest.Phone, serial string) (nodelink.ADBDevice, error) {
	t.Helper()
	return call[nodelink.ADBDevice](t.Context(), t, newExecutor(t, phone.Path), nodelink.MethodADBConnect, nodelink.ADBConnect{Serial: serial})
}

func TestConnectReportsTheNewState(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	phone.AnswerConnect("connected to " + phoneSerial)
	phone.ListAfterConnect(phoneSerial + " device model:Sample_7")
	device, err := connect(t, phone, phoneSerial)
	if want := (nodelink.ADBDevice{Serial: phoneSerial, State: "device", Model: "Sample 7"}); err != nil || device != want {
		t.Fatalf("connect = %+v, %v, want %+v", device, err, want)
	}
	if want := []string{"devices -l", "connect " + phoneSerial, "devices -l"}; !slices.Equal(phone.Calls(), want) {
		t.Fatalf("adb was called with %q, want %q", phone.Calls(), want)
	}
}

func TestConnectLeavesAWorkingConnectionAlone(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	phone.List(phoneSerial + " device")
	if device, err := connect(t, phone, phoneSerial); err != nil || device.State != "device" {
		t.Fatalf("connect = %+v, %v", device, err)
	}
	if want := []string{"devices -l"}; !slices.Equal(phone.Calls(), want) {
		t.Fatalf("adb was called with %q, want %q", phone.Calls(), want)
	}
}

func TestConnectDropsAStaleConnectionFirst(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	phone.List(phoneSerial + " offline")
	phone.AnswerConnect("connected to " + phoneSerial)
	phone.ListAfterConnect(phoneSerial + " device")
	if device, err := connect(t, phone, phoneSerial); err != nil || device.State != "device" {
		t.Fatalf("connect = %+v, %v", device, err)
	}
	if want := []string{"devices -l", "disconnect " + phoneSerial, "connect " + phoneSerial, "devices -l"}; !slices.Equal(phone.Calls(), want) {
		t.Fatalf("adb was called with %q, want %q", phone.Calls(), want)
	}
}

func TestConnectFailsWhenAdbOnlySaysSo(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	phone.AnswerConnect("failed to connect to '" + phoneSerial + "': Connection refused")
	_, err := connect(t, phone, phoneSerial)
	if !nodelink.HasCode(err, nodelink.CodeUnavailable) || !strings.HasSuffix(err.Error(), "adb could not connect: Connection refused") {
		t.Fatalf("error = %v, want the reason adb gave", err)
	}
}

func TestConnectNeedsAnAddressAndAPort(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	for _, serial := range []string{"", "-a", "0123456789ABCDEF", "100.64.0.7", "100.64.0.7:0", "100.64.0.7:99999", "phone.example.com:5555", "100.64.0.7:5555 -a"} {
		if _, err := connect(t, phone, serial); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Errorf("connect(%q) = %v, want invalid", serial, err)
		}
	}
	if calls := phone.Calls(); len(calls) != 0 {
		t.Fatalf("adb ran %q", calls)
	}
}

func TestAMissingBinaryIsAnErrorWithoutTheArguments(t *testing.T) {
	t.Parallel()
	executor := newExecutor(t, t.TempDir()+"/adb")
	request := nodelink.ADBRun{Serial: phoneSerial, Arguments: []string{"shell", "secret-argument"}, Input: "secret-input"}
	_, err := call[nodelink.ADBResult](t.Context(), t, executor, nodelink.MethodADBRun, request)
	if err == nil || strings.Contains(err.Error(), "secret") {
		t.Fatalf("error = %v", err)
	}
}
