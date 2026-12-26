//go:build unix

package adb

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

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
	phone.List(phoneSerial + " device transport_id:1")
	executor := newExecutor(t, phone.Path)
	if _, err := call[nodelink.ADBDevices](t.Context(), t, executor, nodelink.MethodADBDevices, struct{}{}); err != nil {
		t.Fatal(err)
	}
	if executor.phones.IsRunning() {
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
	if !executor.phones.IsRunning() {
		t.Fatal("the server ended with a connection in use")
	}
	view, err := executor.LiveView(t.Context(), nodelink.TerminalOpen{Serial: phoneSerial})
	if err != nil {
		t.Fatal(err)
	}
	executor.letTimePass(2 * idleLimit)
	executor.closeIdle(t.Context())
	if !executor.phones.IsRunning() {
		t.Fatal("the server ended under a live view")
	}
	view.Ended()
	executor.letTimePass(2 * idleLimit)
	executor.closeIdle(t.Context())
	if executor.phones.IsRunning() {
		t.Fatal("the server stays without a connection")
	}
	connect()
	if !executor.phones.IsRunning() {
		t.Fatal("the server did not come back")
	}
}

func TestThePhonesKeepTheirServerWhileTheyConnect(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	phone.List(phoneSerial + " device")
	executor := newExecutor(t, phone.Path)
	ctx, stop := context.WithCancel(t.Context())
	var looking sync.WaitGroup
	defer looking.Wait()
	defer stop()
	looking.Go(func() {
		for ctx.Err() == nil {
			executor.closeIdle(ctx)
		}
	})
	for range 20 {
		if err := executor.ConnectTo(t.Context(), phoneSerial); err != nil {
			t.Fatal(err)
		}
		if !executor.phones.IsRunning() {
			t.Fatal("the server ended while a phone connected")
		}
		executor.letTimePass(2 * idleLimit)
	}
}

func TestAPhoneThatIsJustLetGoConnectsAgain(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	phone.List(phoneSerial + " device")
	executor := newExecutor(t, phone.Path)
	if err := executor.ConnectTo(t.Context(), phoneSerial); err != nil {
		t.Fatal(err)
	}
	executor.letTimePass(2 * idleLimit)
	phone.ListAfterDisconnect()
	phone.ListAfterConnect(phoneSerial + " device")
	phone.AnswerConnect("connected to " + phoneSerial)
	var closing sync.WaitGroup
	closing.Go(func() { executor.closeIdle(t.Context()) })
	until.True(t, "the phone is let go", func() bool { return disconnects(phone) == 1 })
	if err := executor.ConnectTo(t.Context(), phoneSerial); err != nil {
		t.Fatal(err)
	}
	closing.Wait()
	if _, found, err := executor.find(t.Context(), phoneSerial); err != nil || !found {
		t.Fatalf("the phone was let go after it connected again, %v", err)
	}
}
