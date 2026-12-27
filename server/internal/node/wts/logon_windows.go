package wts

import (
	"errors"
	"unsafe"
)

const askTimes = 24

type times struct {
	State        uint32
	SessionID    uint32
	Traffic      [6]uint32
	StationName  [32]uint16
	Domain       [17]uint16
	UserName     [21]uint16
	Connected    int64
	Disconnected int64
	LastInput    int64
	LoggedIn     int64
	Now          int64
}

func LogonOf(id uint32) (loggedIn int64, err error) {
	err = Ask(id, askTimes, func(answer *times, size uint32) error {
		if uintptr(size) < unsafe.Sizeof(times{}) {
			return errors.New("the answer has an unknown form")
		}
		loggedIn = answer.LoggedIn
		return nil
	})
	if err == nil && loggedIn == 0 {
		return 0, errors.New("nobody is logged in to this session")
	}
	return loggedIn, err
}
