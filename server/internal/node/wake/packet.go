package wake

import (
	"bytes"
	"errors"
	"net"
)

const (
	macAddressLength   = 6
	macAddressRepeated = 16
)

func magicPacket(text string) ([]byte, error) {
	address, err := net.ParseMAC(text)
	if err != nil || len(address) != macAddressLength {
		return nil, errors.New("the MAC address is not valid")
	}
	header := bytes.Repeat([]byte{0xff}, macAddressLength)
	return append(header, bytes.Repeat(address, macAddressRepeated)...), nil
}
