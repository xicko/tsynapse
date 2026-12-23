package wake

import (
	"encoding/binary"
	"net/netip"
	"slices"
)

const (
	addressRowSize   = 24
	addressRowForgot = 2
)

func parseAddressTable(table []byte) []neighbour {
	if len(table) < 4 {
		return nil
	}
	rows := slices.Collect(slices.Chunk(table[4:], addressRowSize))
	rows = rows[:min(len(rows), int(binary.NativeEndian.Uint32(table)))]
	var neighbours []neighbour
	for _, row := range rows {
		if len(row) < addressRowSize || binary.NativeEndian.Uint32(row[4:]) != macAddressLength || binary.NativeEndian.Uint32(row[20:]) == addressRowForgot {
			continue
		}
		neighbours = append(neighbours, neighbour{
			link:     int(binary.NativeEndian.Uint32(row)),
			address:  netip.AddrFrom4([4]byte(row[16:20])),
			hardware: slices.Clone(row[8 : 8+macAddressLength]),
		})
	}
	return neighbours
}
