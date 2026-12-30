package wts

import (
	"net/netip"
	"time"
)

const (
	familyIPv4   = 2
	overProtocol = 2
)

type Guest struct {
	Address netip.Addr
	Since   time.Time
}

type clientAddress struct {
	Family uint32
	Bytes  [20]byte
}

func (c clientAddress) address() netip.Addr {
	if c.Family != familyIPv4 {
		return netip.Addr{}
	}
	return netip.AddrFrom4([4]byte(c.Bytes[2:6]))
}
