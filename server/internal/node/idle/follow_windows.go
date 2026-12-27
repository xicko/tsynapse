package idle

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	className = "tsynapse lock"

	sessionChanged = 0x02B1
	firstOwnKind   = 0x8000
	lockChanged    = firstOwnKind
	leave          = firstOwnKind + 1

	onlyMessages   = ^uintptr(2)
	onlyOwnSession = 0
	failed         = -1
)

var (
	sessionLibrary = windows.NewLazySystemDLL("wtsapi32.dll")
	register       = sessionLibrary.NewProc("WTSRegisterSessionNotification")
	unregister     = sessionLibrary.NewProc("WTSUnRegisterSessionNotification")

	registerClass   = userLibrary.NewProc("RegisterClassExW")
	createWindow    = userLibrary.NewProc("CreateWindowExW")
	destroyWindow   = userLibrary.NewProc("DestroyWindow")
	usualAnswer     = userLibrary.NewProc("DefWindowProcW")
	getMessage      = userLibrary.NewProc("GetMessageW")
	dispatchMessage = userLibrary.NewProc("DispatchMessageW")
	postMessage     = userLibrary.NewProc("PostMessageW")
)

type windowClass struct {
	size       uint32
	style      uint32
	answer     uintptr
	extraClass int32
	extraEach  int32
	instance   uintptr
	icon       uintptr
	cursor     uintptr
	background uintptr
	menu       *uint16
	name       *uint16
	smallIcon  uintptr
}

type windowMessage struct {
	window uintptr
	kind   uint32
	first  uintptr
	second uintptr
	time   uint32
	x      int32
	y      int32
}

var openClass = sync.OnceValues(func() (uintptr, error) {
	name, err := windows.UTF16PtrFromString(className)
	if err != nil {
		return 0, err
	}
	class := windowClass{name: name, answer: windows.NewCallback(func(window, kind, first, second uintptr) uintptr {
		if kind == sessionChanged {
			_, _, _ = postMessage.Call(window, lockChanged, 0, 0)
			return 0
		}
		answer, _, _ := usualAnswer.Call(window, kind, first, second)
		return answer
	})}
	class.size = uint32(unsafe.Sizeof(class))
	made, _, err := registerClass.Call(uintptr(unsafe.Pointer(&class)))
	if made == 0 {
		return 0, fmt.Errorf("prepare a window for the signals of the lock: %w", err)
	}
	return made, nil
})

func follow(ctx context.Context, changed func()) error {
	class, err := openClass()
	if err != nil {
		return err
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	window, _, err := createWindow.Call(0, class, 0, 0, 0, 0, 0, 0, onlyMessages, 0, 0, 0)
	if window == 0 {
		return fmt.Errorf("open a window for the signals of the lock: %w", err)
	}
	defer func() { _, _, _ = destroyWindow.Call(window) }()
	if done, _, err := register.Call(window, onlyOwnSession); done == 0 {
		return fmt.Errorf("follow the lock: %w", err)
	}
	defer func() { _, _, _ = unregister.Call(window) }()
	defer context.AfterFunc(ctx, func() { _, _, _ = postMessage.Call(window, leave, 0, 0) })()
	for {
		var next windowMessage
		got, _, err := getMessage.Call(uintptr(unsafe.Pointer(&next)), 0, 0, 0)
		switch {
		case int32(got) == failed:
			return fmt.Errorf("wait for the lock: %w", err)
		case next.kind == leave || ctx.Err() != nil:
			return ctx.Err()
		case next.kind == lockChanged:
			changed()
		default:
			_, _, _ = dispatchMessage.Call(uintptr(unsafe.Pointer(&next)))
		}
	}
}
