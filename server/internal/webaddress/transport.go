package webaddress

import (
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"syscall"
)

const headerLimit = 64 << 10

type RefusedError struct {
	Address netip.Addr
}

func (e RefusedError) Error() string {
	return fmt.Sprintf("the address %s is not allowed", e.Address)
}

func NewTransport(isRefused func(netip.Addr) bool) *http.Transport {
	dialer := &net.Dialer{
		Control: func(_, address string, _ syscall.RawConn) error {
			dialled, err := netip.ParseAddrPort(address)
			if err != nil {
				return fmt.Errorf("read the dialled address: %w", err)
			}
			if isRefused(dialled.Addr()) {
				return RefusedError{Address: dialled.Addr().WithZone("")}
			}
			return nil
		},
	}
	return &http.Transport{
		DialContext:            dialer.DialContext,
		DisableKeepAlives:      true,
		MaxResponseHeaderBytes: headerLimit,
	}
}
