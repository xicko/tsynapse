package vitals

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

const hasHardware = 1

func realCards() (func(name string) bool, error) {
	var table *windows.MibIfTable2
	if err := windows.GetIfTable2Ex(windows.MibIfTableNormal, &table); err != nil {
		return nil, fmt.Errorf("list the network cards: %w", err)
	}
	defer windows.FreeMibTable(unsafe.Pointer(table))
	cards := map[string]bool{}
	for _, row := range unsafe.Slice(&table.Table[0], table.NumEntries) {
		if row.InterfaceAndOperStatusFlags&hasHardware != 0 {
			cards[windows.UTF16ToString(row.Alias[:])] = true
		}
	}
	return func(name string) bool { return cards[name] }, nil
}
