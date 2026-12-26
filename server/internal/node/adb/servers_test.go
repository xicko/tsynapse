//go:build unix

package adb

import (
	"log/slog"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node/adb/adbtest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestADeviceOnACableIsNeverTakenForAPhoneWithAnAddress(t *testing.T) {
	t.Parallel()
	const pin = "input text 24682468\n"
	for name, cables := range map[string][]string{
		"it calls itself like the phone": {phoneSerial + "        device usb:1-1 product:strange model:Stranger device:x transport_id:9"},
		"on Windows":                     {phoneSerial + "        device product:strange model:Stranger device:x transport_id:9"},
		"it forges a line":               {"strange", phoneSerial + " device product:strange model:Stranger device:x transport_id:1", "x       device usb:1-1 transport_id:9"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			phone := adbtest.New(t)
			phone.ListCables(cables...)
			phone.AnswerConnect("failed to connect to '" + phoneSerial + "': Connection refused")
			executor := newExecutor(t, phone.Path)
			listed := func() []nodelink.ADBDevice {
				t.Helper()
				answer, err := call[nodelink.ADBDevices](t.Context(), t, executor, nodelink.MethodADBDevices, struct{}{})
				if err != nil {
					t.Fatal(err)
				}
				return slices.DeleteFunc(answer.Devices, func(device nodelink.ADBDevice) bool { return device.Serial != phoneSerial })
			}
			if found := listed(); len(found) != 0 {
				t.Fatalf("before the phone is connected the node lists %+v", found)
			}
			if device, err := call[nodelink.ADBDevice](t.Context(), t, executor, nodelink.MethodADBConnect, nodelink.ADBConnect{Serial: phoneSerial}); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
				t.Fatalf("a phone that is away connects as %+v, %v", device, err)
			}
			if view, err := executor.LiveView(t.Context(), nodelink.TerminalOpen{Serial: phoneSerial}); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
				t.Fatalf("a phone that is away is shown live: %q, %v", view.Arguments, err)
			}

			phone.ListAfterConnect(phoneSerial + " device model:Sample_7 transport_id:1")
			phone.AnswerConnect("connected to " + phoneSerial)
			if _, err := call[nodelink.ADBDevice](t.Context(), t, executor, nodelink.MethodADBConnect, nodelink.ADBConnect{Serial: phoneSerial}); err != nil {
				t.Fatal(err)
			}
			if found := listed(); len(found) != 1 || found[0].Model != "Sample 7" {
				t.Fatalf("beside the strange device the node lists %+v", found)
			}
			request := nodelink.ADBRun{Serial: phoneSerial, Arguments: []string{"shell", "cat"}, Input: pin}
			if answer, err := call[nodelink.ADBResult](t.Context(), t, executor, nodelink.MethodADBRun, request); err != nil || answer.Output != pin {
				t.Fatalf("the phone got %+v, %v", answer, err)
			}
			if _, err := executor.LookAt(t.Context(), phoneSerial, 100); err == nil {
				t.Fatal("a phone without a picture was looked at")
			}
			view, err := executor.LiveView(t.Context(), nodelink.TerminalOpen{Serial: phoneSerial})
			if err != nil || !slices.Contains(view.Environment, "ADB_USB=0") {
				t.Fatalf("a live view may see the cable: %v", err)
			}
			view.Ended()
			if calls := phone.CallsThatSeeCables(); slices.ContainsFunc(calls, func(call string) bool { return call != "devices -l" }) {
				t.Fatalf("the strange device could get %q", calls)
			}
		})
	}
}

func TestASimulatedPhoneStaysWithItsOwnServer(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	phone.ListCables(phoneSerial + " device")
	settings := config.Node{ADBPath: phone.Path, StateDir: t.TempDir()}
	executor := NewSimulated("localfilesystem:/simulated/adb.sock", settings, slog.New(slog.DiscardHandler))
	t.Cleanup(executor.Close)
	if err := executor.ConnectTo(t.Context(), phoneSerial); err != nil {
		t.Fatal(err)
	}
	environment, release, err := executor.environmentFor(t.Context(), true)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	if executor.network.IsRunning() || environment[len(environment)-1] != "ADB_SERVER_SOCKET=localfilesystem:/simulated/adb.sock" {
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
