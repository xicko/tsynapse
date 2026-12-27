package wts

import (
	"errors"
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	OwnSession = ^uint32(0)

	currentServer = 0
	askDetails    = 25
	firstLevel    = 1
	stateLocked   = 0
)

var querySession = windows.NewLazySystemDLL("wtsapi32.dll").NewProc("WTSQuerySessionInformationW")

type Details struct {
	level uint32
	_     [2]uint32
	State uint32
	flags int32
}

func (d Details) IsLocked() bool {
	return d.flags == stateLocked
}

func DetailsOf(id uint32) (details Details, err error) {
	err = Ask(id, askDetails, func(answer *Details, size uint32) error {
		if uintptr(size) < unsafe.Sizeof(Details{}) || answer.level != firstLevel {
			return errors.New("the answer has an unknown form")
		}
		details = *answer
		return nil
	})
	return details, err
}

func Ask[T any](id uint32, question uintptr, use func(answer *T, size uint32) error) error {
	var answer *T
	var size uint32
	done, _, err := querySession.Call(currentServer, uintptr(id), question, uintptr(unsafe.Pointer(&answer)), uintptr(unsafe.Pointer(&size)))
	if done == 0 {
		return fmt.Errorf("look at the session: %w", err)
	}
	defer windows.WTSFreeMemory(uintptr(unsafe.Pointer(answer)))
	return use(answer, size)
}
