package processes

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net/netip"
	"os"
	"slices"
	"strconv"
	"strings"
)

const listenState = "0A"

func listening(_ context.Context, members []Member) (listeners, error) {
	held := socketsOf(members)
	var found listeners
	for _, table := range []string{"net/tcp", "net/tcp6"} {
		content, err := fs.ReadFile(os.DirFS("/proc"), table)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return listeners{}, fmt.Errorf("list the open ports: %w", err)
		}
		for line := range strings.Lines(string(content)) {
			if place, inode, isListening := listenerIn(line); isListening {
				found.add(place, held[inode])
			}
		}
	}
	return found, nil
}

func listenerIn(line string) (place netip.AddrPort, inode string, isListening bool) {
	fields := strings.Fields(line)
	if len(fields) < 10 || fields[3] != listenState {
		return netip.AddrPort{}, "", false
	}
	host, port, _ := strings.Cut(fields[1], ":")
	address, err := hex.DecodeString(host)
	number, portErr := strconv.ParseUint(port, 16, 16)
	if err != nil || portErr != nil {
		return netip.AddrPort{}, "", false
	}
	for word := range slices.Chunk(address, 4) {
		slices.Reverse(word)
	}
	parsed, isAddress := netip.AddrFromSlice(address)
	return netip.AddrPortFrom(parsed.Unmap(), uint16(number)), fields[9], isAddress
}

func socketsOf(members []Member) map[string]bool {
	held := map[string]bool{}
	for _, member := range members {
		folder := fmt.Sprintf("/proc/%d/fd/", member.ID)
		opened, err := os.ReadDir(folder)
		if err != nil {
			continue
		}
		for _, descriptor := range opened {
			target, err := os.Readlink(folder + descriptor.Name())
			if inode, isSocket := strings.CutPrefix(target, "socket:["); isSocket && err == nil {
				held[strings.TrimSuffix(inode, "]")] = true
			}
		}
	}
	return held
}
