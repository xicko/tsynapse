package idle

import (
	"context"
	"fmt"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/xicko/tsynapse/server/internal/node/wts"
)

const usedFromAfar = 0x1000

var (
	userLibrary   = windows.NewLazySystemDLL("user32.dll")
	lastInput     = userLibrary.NewProc("GetLastInputInfo")
	systemMetrics = userLibrary.NewProc("GetSystemMetrics")
	tickCount     = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetTickCount")
)

type lastInputInfo struct {
	size uint32
	time uint32
}

func look(context.Context) (State, error) {
	last := lastInputInfo{}
	last.size = uint32(unsafe.Sizeof(last))
	if done, _, err := lastInput.Call(uintptr(unsafe.Pointer(&last))); done == 0 {
		return State{}, fmt.Errorf("%w: %w", errSilent, err)
	}
	now, _, _ := tickCount.Call()
	return State{Unused: time.Duration(uint32(now)-last.time) * time.Millisecond, IsAway: isAway()}, nil
}

func isAway() bool {
	if afar, _, _ := systemMetrics.Call(usedFromAfar); afar != 0 {
		return true
	}
	session, err := wts.DetailsOf(wts.OwnSession)
	return err == nil && (session.IsLocked() || session.State != windows.WTSActive)
}
