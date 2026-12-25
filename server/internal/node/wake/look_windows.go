package wake

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"slices"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	isHardware      = 1
	addressAttempts = 4
)

var getIPNetTable = windows.NewLazySystemDLL("iphlpapi.dll").NewProc("GetIpNetTable")

func look(context.Context) (survey, error) {
	interfaces, err := systemInterfaces()
	if err != nil {
		return survey{}, fmt.Errorf("list the network interfaces: %w", err)
	}
	cards, err := readHardware()
	if err != nil {
		return survey{}, fmt.Errorf("list the network cards: %w", err)
	}
	gateways, err := readGateways()
	if err != nil {
		return survey{}, fmt.Errorf("read the routes: %w", err)
	}
	table, err := readAddressTable()
	if err != nil {
		return survey{}, fmt.Errorf("read the neighbours: %w", err)
	}
	return survey{cards: cards, interfaces: interfaces, gateways: gateways, neighbours: parseAddressTable(table)}, nil
}

func readHardware() ([]hardwareCard, error) {
	var table *windows.MibIfTable2
	if err := windows.GetIfTable2Ex(windows.MibIfTableNormal, &table); err != nil {
		return nil, err
	}
	defer windows.FreeMibTable(unsafe.Pointer(table))
	var cards []hardwareCard
	for _, row := range unsafe.Slice(&table.Table[0], table.NumEntries) {
		medium, physical := mediumOf(row.Type)
		if !physical || row.InterfaceAndOperStatusFlags&isHardware == 0 || row.PhysicalAddressLength != macAddressLength {
			continue
		}
		cards = append(cards, hardwareCard{
			name:    windows.UTF16ToString(row.Alias[:]),
			model:   windows.UTF16ToString(row.Description[:]),
			id:      row.InterfaceGuid.String(),
			medium:  medium,
			address: slices.Clone(net.HardwareAddr(row.PermanentPhysicalAddress[:macAddressLength])),
			links:   []int{int(row.InterfaceIndex)},
		})
	}
	return cards, nil
}

func mediumOf(kind uint32) (nodelink.CardMedium, bool) {
	switch kind {
	case windows.IF_TYPE_ETHERNET_CSMACD:
		return nodelink.MediumWired, true
	case windows.IF_TYPE_IEEE80211:
		return nodelink.MediumWireless, true
	default:
		return nodelink.MediumUnknown, false
	}
}

func readGateways() ([]gateway, error) {
	var table *windows.MibIpForwardTable2
	if err := windows.GetIpForwardTable2(windows.AF_INET, &table); err != nil {
		return nil, err
	}
	defer windows.FreeMibTable(unsafe.Pointer(table))
	var gateways []gateway
	for _, row := range table.Rows() {
		next := (*windows.RawSockaddrInet4)(unsafe.Pointer(&row.NextHop)).Addr
		if row.DestinationPrefix.PrefixLength == 0 && next != [4]byte{} {
			gateways = append(gateways, gateway{link: int(row.InterfaceIndex), address: netip.AddrFrom4(next)})
		}
	}
	return gateways, nil
}

func readAddressTable() ([]byte, error) {
	size := uint32(4 << 10)
	for range addressAttempts {
		table := make([]byte, size)
		code, _, _ := getIPNetTable.Call(uintptr(unsafe.Pointer(&table[0])), uintptr(unsafe.Pointer(&size)), 0)
		switch problem := syscall.Errno(code); problem {
		case 0:
			return table, nil
		case windows.ERROR_NO_DATA:
			return nil, nil
		case windows.ERROR_INSUFFICIENT_BUFFER:
		default:
			return nil, problem
		}
	}
	return nil, errors.New("the table grows faster than it can be read")
}
