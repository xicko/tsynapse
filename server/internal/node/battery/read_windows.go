package battery

import (
	"context"
	"fmt"
	"syscall"
	"unsafe"
)

var getSystemPowerStatus = syscall.NewLazyDLL("kernel32.dll").NewProc("GetSystemPowerStatus")

func readBattery(context.Context) (reading, error) {
	var status powerStatus
	succeeded, _, err := getSystemPowerStatus.Call(uintptr(unsafe.Pointer(&status)))
	if succeeded == 0 {
		return reading{}, fmt.Errorf("ask windows for the power status: %w", err)
	}
	return parsePowerStatus(status)
}
