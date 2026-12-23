package terminal

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func sessionMembers(leader int) ([]int, error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, fmt.Errorf("list processes: %w", err)
	}
	var members []int
	for _, entry := range entries {
		id, err := strconv.Atoi(entry.Name())
		if err == nil && belongsTo(leader, id) && !isZombie(id) {
			members = append(members, id)
		}
	}
	return members, nil
}

func isZombie(process int) bool {
	details, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(process), "stat"))
	if err != nil {
		return true
	}
	return stateOf(details) == 'Z'
}

func stateOf(details []byte) byte {
	name := bytes.LastIndexByte(details, ')')
	if name < 0 || name+2 >= len(details) {
		return 0
	}
	return details[name+2]
}

func programName(process int) string {
	name, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(process), "comm"))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(name))
}
