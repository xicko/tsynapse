package ownserver

import "net"

func chooseAddress(string, string) (address, error) {
	free, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		return address{}, err
	}
	path := free.Addr().String()
	return address{network: "tcp4", path: path}, free.Close()
}
