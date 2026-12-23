package awake

import (
	"context"
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	simpleReason   = 1
	systemRequired = 1
)

var (
	kernel        = windows.NewLazySystemDLL("kernel32.dll")
	createRequest = kernel.NewProc("PowerCreateRequest")
	setRequest    = kernel.NewProc("PowerSetRequest")
	clearRequest  = kernel.NewProc("PowerClearRequest")
)

type reasonContext struct {
	version uint32
	flags   uint32
	reason  *uint16
	unused  [2]uintptr
}

type request windows.Handle

func take(context.Context) (Hold, error) {
	reason, err := windows.UTF16PtrFromString("An agent or a terminal of tsynapse is in use")
	if err != nil {
		return nil, fmt.Errorf("write the reason to stay awake: %w", err)
	}
	details := reasonContext{flags: simpleReason, reason: reason}
	handle, _, err := createRequest.Call(uintptr(unsafe.Pointer(&details)))
	if windows.Handle(handle) == windows.InvalidHandle || handle == 0 {
		return nil, fmt.Errorf("prepare a power request: %w", err)
	}
	if done, _, err := setRequest.Call(handle, systemRequired); done == 0 {
		_ = windows.CloseHandle(windows.Handle(handle))
		return nil, fmt.Errorf("set a power request: %w", err)
	}
	return request(handle), nil
}

func (request) Ended() bool {
	return false
}

func (r request) Release() {
	_, _, _ = clearRequest.Call(uintptr(r), systemRequired)
	_ = windows.CloseHandle(windows.Handle(r))
}
