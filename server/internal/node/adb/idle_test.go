//go:build unix

package adb

import (
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/adb/adbtest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (e *Executor) letTimePass(duration time.Duration) {
	e.connections.mutex.Lock()
	defer e.connections.mutex.Unlock()
	for serial, used := range e.connections.used {
		e.connections.used[serial] = used.Add(-duration)
	}
}

func disconnects(phone *adbtest.Phone) int {
	count := 0
	for _, call := range phone.Calls() {
		if call == "disconnect "+phoneSerial {
			count++
		}
	}
	return count
}

func TestAConnectionThatNobodyUsesIsClosed(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	phone.AnswerConnect("connected to " + phoneSerial)
	phone.ListAfterConnect(phoneSerial + " device")
	executor := newExecutor(t, phone.Path)
	if _, err := call[nodelink.ADBDevice](t.Context(), t, executor, nodelink.MethodADBConnect, nodelink.ADBConnect{Serial: phoneSerial}); err != nil {
		t.Fatal(err)
	}
	executor.letTimePass(idleLimit - time.Minute)
	executor.closeIdle(t.Context())
	if disconnects(phone) != 0 {
		t.Fatal("closed too early")
	}
	request := nodelink.ADBRun{Serial: phoneSerial, Arguments: []string{"shell", "true"}}
	if _, err := call[nodelink.ADBResult](t.Context(), t, executor, nodelink.MethodADBRun, request); err != nil {
		t.Fatal(err)
	}
	executor.letTimePass(idleLimit - time.Minute)
	executor.closeIdle(t.Context())
	if disconnects(phone) != 0 {
		t.Fatal("a command did not count as use")
	}
	executor.letTimePass(time.Minute)
	executor.closeIdle(t.Context())
	executor.closeIdle(t.Context())
	if got := disconnects(phone); got != 1 {
		t.Fatalf("closed %d times, want once: %q", got, phone.Calls())
	}
}

func TestTheServerOfThePhonesEndsWithTheirLastConnection(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	phone.ListCables(phoneSerial+" device transport_id:4", "USB0123 device usb:1-1 transport_id:5")
	phone.List(phoneSerial + " device transport_id:1")
	executor := newExecutor(t, phone.Path)
	if _, err := call[nodelink.ADBDevices](t.Context(), t, executor, nodelink.MethodADBDevices, struct{}{}); err != nil {
		t.Fatal(err)
	}
	if executor.network.IsRunning() {
		t.Fatal("a look at the phones started a server")
	}
	connect := func() {
		t.Helper()
		if _, err := call[nodelink.ADBDevice](t.Context(), t, executor, nodelink.MethodADBConnect, nodelink.ADBConnect{Serial: phoneSerial}); err != nil {
			t.Fatal(err)
		}
	}
	connect()
	executor.letTimePass(idleLimit - time.Minute)
	executor.closeIdle(t.Context())
	if !executor.network.IsRunning() {
		t.Fatal("the server ended with a connection in use")
	}
	view, err := executor.LiveView(t.Context(), nodelink.TerminalOpen{Serial: phoneSerial})
	if err != nil {
		t.Fatal(err)
	}
	executor.letTimePass(2 * idleLimit)
	executor.closeIdle(t.Context())
	if !executor.network.IsRunning() {
		t.Fatal("the server ended under a live view")
	}
	view.Ended()
	executor.letTimePass(2 * idleLimit)
	executor.closeIdle(t.Context())
	if executor.network.IsRunning() {
		t.Fatal("the server stays without a connection")
	}
	connect()
	if !executor.network.IsRunning() {
		t.Fatal("the server did not come back")
	}
	if calls := phone.CallsThatSeeCables(); slices.ContainsFunc(calls, func(call string) bool { return call != "devices -l" }) {
		t.Fatalf("connections of somebody else were touched: %q", calls)
	}
}
