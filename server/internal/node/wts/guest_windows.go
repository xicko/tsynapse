package wts

import (
	"errors"
	"net/netip"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"tailscale.com/net/netstat"
)

const (
	askAddress  = 14
	askProtocol = 16

	portOfRDP     = 3389
	isEstablished = "ESTABLISHED"
)

func GuestOf(id uint32) (guest Guest, isRemote bool, err error) {
	details, err := DetailsOf(id)
	if err != nil || details.State != windows.WTSActive {
		return Guest{}, false, err
	}
	err = Ask(id, askProtocol, func(answer *uint16, size uint32) error {
		if uintptr(size) < unsafe.Sizeof(*answer) {
			return errors.New("the protocol of the session has an unknown form")
		}
		isRemote = *answer == overProtocol
		return nil
	})
	if err != nil || !isRemote {
		return Guest{}, false, err
	}
	err = Ask(id, askAddress, func(answer *clientAddress, size uint32) error {
		if uintptr(size) < unsafe.Sizeof(clientAddress{}) {
			return errors.New("the address of the session has an unknown form")
		}
		guest.Address = answer.address()
		return nil
	})
	if err != nil {
		return Guest{}, false, err
	}
	if !guest.Address.IsValid() {
		guest.Address = onlyGuestAtThePort()
	}
	err = Ask(id, askTimes, func(answer *times, size uint32) error {
		if uintptr(size) < unsafe.Sizeof(times{}) {
			return errors.New("the times of the session have an unknown form")
		}
		if answer.Connected > 0 {
			connected := windows.Filetime{LowDateTime: uint32(answer.Connected), HighDateTime: uint32(answer.Connected >> 32)}
			guest.Since = time.Unix(0, connected.Nanoseconds())
		}
		return nil
	})
	return guest, err == nil, err
}

func onlyGuestAtThePort() netip.Addr {
	table, err := netstat.Get()
	if err != nil {
		return netip.Addr{}
	}
	var found netip.Addr
	for _, one := range table.Entries {
		if one.Local.Port() != portOfRDP || one.State != isEstablished {
			continue
		}
		if found.IsValid() && found != one.Remote.Addr() {
			return netip.Addr{}
		}
		found = one.Remote.Addr()
	}
	return found
}
