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
	executor := newExecutor(phone.Path)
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

func TestAConnectionOfSomebodyElseStaysOpen(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	phone.List(phoneSerial+" device", "USB0123 device")
	executor := newExecutor(phone.Path)
	if _, err := call[nodelink.ADBDevice](t.Context(), t, executor, nodelink.MethodADBConnect, nodelink.ADBConnect{Serial: phoneSerial}); err != nil {
		t.Fatal(err)
	}
	executor.letTimePass(2 * idleLimit)
	executor.closeIdle(t.Context())
	if disconnects(phone) != 0 || slices.Contains(phone.Calls(), "disconnect USB0123") {
		t.Fatalf("calls = %q", phone.Calls())
	}
}
