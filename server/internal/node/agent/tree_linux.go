package agent

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strconv"
)

const (
	parentField  = 1
	groupField   = 2
	startedField = 19
)

func listProcesses(marker string) ([]member, error) {
	table := os.DirFS("/proc")
	entries, err := fs.ReadDir(table, ".")
	if err != nil {
		return nil, fmt.Errorf("list processes: %w", err)
	}
	var found []member
	for _, entry := range entries {
		id, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}
		details, err := fs.ReadFile(table, entry.Name()+"/stat")
		if err != nil {
			continue
		}
		process, running := parseStat(details)
		if !running {
			continue
		}
		process.id = id
		if variables, err := fs.ReadFile(table, entry.Name()+"/environ"); err == nil && marker != "" {
			process.marked = hasVariable(variables, marker)
		}
		found = append(found, process)
	}
	return found, nil
}

func parseStat(details []byte) (member, bool) {
	name := bytes.LastIndexByte(details, ')')
	if name < 0 {
		return member{}, false
	}
	fields := bytes.Fields(details[name+1:])
	if len(fields) <= startedField || bytes.Equal(fields[0], []byte("Z")) {
		return member{}, false
	}
	parent, parentErr := strconv.Atoi(string(fields[parentField]))
	group, groupErr := strconv.Atoi(string(fields[groupField]))
	started, startedErr := strconv.ParseInt(string(fields[startedField]), 10, 64)
	if parentErr != nil || groupErr != nil || startedErr != nil {
		return member{}, false
	}
	return member{parent: parent, group: group, started: started}, true
}

func hasVariable(variables []byte, marker string) bool {
	return slices.ContainsFunc(bytes.Split(variables, []byte{0}), func(entry []byte) bool { return string(entry) == marker })
}
