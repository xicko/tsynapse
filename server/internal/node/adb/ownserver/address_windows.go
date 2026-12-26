package ownserver

import (
	"net"
	"net/netip"
	"os"
)

const (
	network    = "tcp4"
	loopback   = "127.0.0.1"
	folderMode = 0o700
)

func chooseAddress(folder, name string) (address, error) {
	if folder != "" {
		if err := os.MkdirAll(folder, folderMode); err != nil {
			return address{}, err
		}
	}
	free, err := net.ListenTCP(network, net.TCPAddrFromAddrPort(netip.AddrPortFrom(netip.MustParseAddr(loopback), 0)))
	if err != nil {
		return address{}, err
	}
	path := free.Addr().String()
	return address{network: network, path: path, note: noteIn(folder, name)}, free.Close()
}

func leftovers(folder, name string) []address {
	if kept, isOurs := keptIn(folder, name); isOurs {
		return []address{kept}
	}
	return nil
}

func addressAt(path, _ string) (address, bool) {
	place, err := netip.ParseAddrPort(path)
	return address{network: network, path: path}, err == nil && place.Addr().String() == loopback
}
