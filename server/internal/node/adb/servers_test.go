//go:build unix

package adb

import (
	"log/slog"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node/adb/adbtest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestNothingGoesToTheUsualServer(t *testing.T) {
	t.Parallel()
	const pin = "input text 24682468\n"
	phone := adbtest.New(t)
	phone.AnswerConnect("failed to connect to '" + phoneSerial + "': Connection refused")
	phone.AnswerPair("Successfully paired")
	executor := newExecutor(t, phone.Path)
	if listed, err := call[nodelink.ADBDevices](t.Context(), t, executor, nodelink.MethodADBDevices, struct{}{}); err != nil || len(listed.Devices) != 0 || len(phone.Calls()) != 0 {
		t.Fatalf("before the first phone the node lists %+v, %v after %q", listed, err, phone.Calls())
	}
	if device, err := call[nodelink.ADBDevice](t.Context(), t, executor, nodelink.MethodADBConnect, nodelink.ADBConnect{Serial: phoneSerial}); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
		t.Fatalf("a phone that is away connects as %+v, %v", device, err)
	}
	if view, err := executor.LiveView(t.Context(), nodelink.TerminalOpen{Serial: phoneSerial}); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
		t.Fatalf("a phone that is away is shown live: %q, %v", view.Arguments, err)
	}
	phone.ListAfterConnect(phoneSerial + " device")
	phone.AnswerConnect("connected to " + phoneSerial)
	if err := executor.ConnectTo(t.Context(), phoneSerial); err != nil {
		t.Fatal(err)
	}
	if listed, err := call[nodelink.ADBDevices](t.Context(), t, executor, nodelink.MethodADBDevices, struct{}{}); err != nil || len(listed.Devices) != 1 {
		t.Fatalf("with one phone the node lists %+v, %v", listed, err)
	}
	request := nodelink.ADBRun{Serial: phoneSerial, Arguments: []string{"shell", "cat"}, Input: pin}
	if answer, err := call[nodelink.ADBResult](t.Context(), t, executor, nodelink.MethodADBRun, request); err != nil || answer.Output != pin {
		t.Fatalf("the phone got %+v, %v", answer, err)
	}
	if _, err := executor.LookAt(t.Context(), phoneSerial, 100); err == nil {
		t.Fatal("a phone without a picture was looked at")
	}
	if _, err := call[nodelink.ADBPaired](t.Context(), t, executor, nodelink.MethodADBPair, nodelink.ADBPair{Address: "100.64.0.7:37123", Code: "123456"}); err != nil {
		t.Fatal(err)
	}
	view, err := executor.LiveView(t.Context(), nodelink.TerminalOpen{Serial: phoneSerial})
	if err != nil || !slices.Contains(view.Environment, "ADB_USB=0") || !slices.ContainsFunc(view.Environment, func(variable string) bool { return strings.HasPrefix(variable, "ADB_SERVER_SOCKET=") }) {
		t.Fatalf("a live view may use another server: %v", err)
	}
	view.Ended()
	executor.letTimePass(2 * idleLimit)
	executor.closeIdle(t.Context())
	if disconnects(phone) != 1 {
		t.Fatal("the phone was not let go")
	}
	if calls := phone.CallsToTheUsualServer(); len(calls) != 0 {
		t.Fatalf("the usual server got %q", calls)
	}
}

func TestASimulatedPhoneStaysWithItsOwnServer(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	phone.List(phoneSerial + " device")
	settings := config.Node{ADBPath: phone.Path, StateDir: t.TempDir()}
	executor := NewSimulated("localfilesystem:/simulated/adb.sock", settings, slog.New(slog.DiscardHandler))
	t.Cleanup(executor.Close)
	if listed, err := call[nodelink.ADBDevices](t.Context(), t, executor, nodelink.MethodADBDevices, struct{}{}); err != nil || len(listed.Devices) != 1 {
		t.Fatalf("a simulated phone is listed as %+v, %v", listed, err)
	}
	if err := executor.ConnectTo(t.Context(), phoneSerial); err != nil {
		t.Fatal(err)
	}
	environment, release, err := executor.environmentFor(t.Context(), phoneSerial)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	if executor.phones.IsRunning() || environment[len(environment)-1] != "ADB_SERVER_SOCKET=localfilesystem:/simulated/adb.sock" {
		t.Fatal("a simulated phone is reached with the server for the phones of the owner")
	}
}

func TestAnAdbThatCannotLeaveOutCablesGetsNoPhone(t *testing.T) {
	t.Parallel()
	for version, isEnough := range map[string]bool{
		"1:8.1.0+r23-5ubuntu2": false, "28.0.2-5303910": false, "29.0.0-5531860": false, "4986621": false, "": false,
		"28.0.2-debian": true, "29.0.1-5644136": true, "29.0.6-debian": true, "34.0.4-debian": true, "36.0.0-13206524": true,
	} {
		phone := adbtest.New(t)
		phone.Version(version)
		phone.List(phoneSerial + " device")
		_, err := call[nodelink.ADBDevice](t.Context(), t, newExecutor(t, phone.Path), nodelink.MethodADBConnect, nodelink.ADBConnect{Serial: phoneSerial})
		if isEnough != (err == nil) || !isEnough && !nodelink.IsADBTooOld(err) {
			t.Errorf("version %q: %v", version, err)
		}
		if calls := phone.Calls(); !isEnough && len(calls) != 0 {
			t.Errorf("version %q: adb was called with %q", version, calls)
		}
	}
}
