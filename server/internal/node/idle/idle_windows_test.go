package idle

import (
	"context"
	"errors"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/xicko/tsynapse/server/internal/until"
)

const (
	screenLocked   = 7
	screenUnlocked = 8
)

func TestWindowsSaysWhenItWasLastUsed(t *testing.T) {
	t.Parallel()
	if got, err := Look(t.Context()); err != nil || got.Unused < 0 {
		t.Fatalf("Look() = %+v, %v", got, err)
	}
}

func TestTheLockIsHeardUntilTheEnd(t *testing.T) {
	t.Parallel()
	name, err := windows.UTF16PtrFromString(className)
	if err != nil {
		t.Fatal(err)
	}
	findWindow := userLibrary.NewProc("FindWindowExW")
	for range 2 {
		ctx, stop := context.WithCancel(t.Context())
		heard, ended := make(chan struct{}), make(chan error, 1)
		go func() { ended <- Follow(ctx, func() { heard <- struct{}{} }) }()
		var window uintptr
		until.True(t, "the window is open", func() bool {
			window, _, _ = findWindow.Call(onlyMessages, 0, uintptr(unsafe.Pointer(name)), 0)
			return window != 0
		})
		for _, change := range []uintptr{screenLocked, screenUnlocked} {
			_, _, _ = postMessage.Call(window, sessionChanged, change, 1)
			select {
			case <-heard:
			case err := <-ended:
				t.Fatalf("Follow() = %v", err)
			case <-time.After(10 * time.Second):
				t.Fatal("the lock is not heard")
			}
		}
		stop()
		if err := until.Received(t, ended); !errors.Is(err, context.Canceled) {
			t.Fatalf("Follow() = %v", err)
		}
	}
}
