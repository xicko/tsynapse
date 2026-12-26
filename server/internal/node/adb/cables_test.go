//go:build unix

package adb

import (
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/adb/adbtest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func listOf(t *testing.T, executor *Executor, search nodelink.ADBList) []nodelink.ADBDevice {
	t.Helper()
	listed, err := call[nodelink.ADBDevices](t.Context(), t, executor, nodelink.MethodADBDevices, search)
	if err != nil {
		t.Fatal(err)
	}
	return listed.Devices
}

func TestAPhoneOnACableIsReachedByItsNumber(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	phone.ListCables(
		"0123*(4) device usb:1-1 model:Sample transport_id:7",
		phoneSerial+" device usb:1-2 model:Stranger transport_id:8",
		"emulator-5554 device transport_id:9",
		"adb-SAMPLE-abc._adb-tls-connect._tcp device transport_id:10",
	)
	executor := newExecutor(t, phone.Path)
	if found := listOf(t, executor, nodelink.ADBList{}); len(found) != 0 {
		t.Fatalf("without a look the node lists %+v", found)
	}
	found := listOf(t, executor, nodelink.ADBList{LooksForCables: true})
	if len(found) != 1 || found[0].Model != "Sample" {
		t.Fatalf("on the cables the node lists %+v", found)
	}
	if again := listOf(t, executor, nodelink.ADBList{}); !slices.Equal(again, found) {
		t.Fatalf("after the look the node lists %+v", again)
	}
	serial := nodelink.OnCable(found[0].Cable)
	if _, err := executor.Do(t.Context(), serial, time.Minute, "shell", "true"); err != nil {
		t.Fatal(err)
	}
	view, err := executor.LiveView(t.Context(), nodelink.TerminalOpen{Serial: serial, Command: []string{"logcat"}})
	if err != nil || slices.Contains(view.Environment, "ADB_USB=0") {
		t.Fatalf("the live view does not see the cable, %v", err)
	}
	view.Ended()
	if want := []string{phone.Path, "-t", "7", "logcat"}; !slices.Equal(view.Arguments, want) {
		t.Fatalf("the live view runs %q, want %q", view.Arguments, want)
	}
	cable, _ := nodelink.CableIn(serial)
	for name, wrong := range map[string]nodelink.Cable{"another number": {Server: cable.Server, Transport: "8"}, "a server that ended": {Server: "ENDED", Transport: "7"}} {
		if _, err := executor.LiveView(t.Context(), nodelink.TerminalOpen{Serial: nodelink.OnCable(wrong.String())}); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
			t.Errorf("%s gives %v", name, err)
		}
	}
	executor.cables.End()
	if _, err := executor.Do(t.Context(), serial, time.Minute, "shell", "true"); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
		t.Fatalf("whoever is on the cable next gets the command, %v", err)
	}
	if calls := phone.Calls(); !slices.Equal(calls, []string{"-t 7 shell true"}) || len(phone.CallsToTheUsualServer()) != 0 || executor.phones.IsRunning() {
		t.Fatalf("adb was called with %q", calls)
	}
}
