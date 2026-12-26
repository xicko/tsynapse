package clocktest

import (
	"time"
	"unsafe"
)

type parts struct {
	wall uint64
	ext  int64
	loc  *time.Location
}

func BeforeNap(nap time.Duration) time.Time {
	moment := time.Now().Add(-nap)
	(*parts)(unsafe.Pointer(&moment)).ext += int64(nap)
	return moment
}
