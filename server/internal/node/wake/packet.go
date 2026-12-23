package wake

import (
	"bytes"
	"errors"
	"net"
	"slices"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	macAddressLength   = 6
	macAddressRepeated = 16
	mostAddresses      = 8
)

func magicPackets(request nodelink.WakeSend) ([][]byte, error) {
	addresses := slices.Clone(request.MACAddresses)
	if !slices.Contains(addresses, request.MACAddress) {
		addresses = append(addresses, request.MACAddress)
	}
	if len(addresses) > mostAddresses {
		return nil, errors.New("there are too many MAC addresses")
	}
	packets := make([][]byte, 0, len(addresses))
	for _, address := range addresses {
		packet, err := magicPacket(address)
		if err != nil {
			return nil, err
		}
		packets = append(packets, packet)
	}
	return packets, nil
}

func magicPacket(text string) ([]byte, error) {
	address, err := net.ParseMAC(text)
	if err != nil || len(address) != macAddressLength {
		return nil, errors.New("the MAC address is not valid")
	}
	header := bytes.Repeat([]byte{0xff}, macAddressLength)
	return append(header, bytes.Repeat(address, macAddressRepeated)...), nil
}
