package processes

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"time"
)

const (
	stateField   = 0
	parentField  = 1
	groupField   = 2
	sessionField = 3
	spentField   = 11
	reapedField  = 13
	startedField = 19

	residentField = 1
	sharedField   = 2

	tick = 10 * time.Millisecond

	zombie  = "Z"
	stopped = "T"
)

func listProcesses(withMarks bool) ([]member, error) {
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
		if withMarks {
			if variables, err := fs.ReadFile(table, entry.Name()+"/environ"); err == nil {
				process.mark = markIn(variables)
			}
		}
		found = append(found, process)
	}
	return found, nil
}

func isStopped(id int) bool {
	details, err := fs.ReadFile(os.DirFS("/proc"), strconv.Itoa(id)+"/stat")
	fields := fieldsOf(details)
	return err == nil && len(fields) > stateField && string(fields[stateField]) == stopped
}

func fieldsOf(details []byte) [][]byte {
	name := bytes.LastIndexByte(details, ')')
	if name < 0 {
		return nil
	}
	return bytes.Fields(details[name+1:])
}

func parseStat(details []byte) (member, bool) {
	fields := fieldsOf(details)
	if len(fields) <= startedField || string(fields[stateField]) == zombie {
		return member{}, false
	}
	parent, parentErr := strconv.Atoi(string(fields[parentField]))
	group, groupErr := strconv.Atoi(string(fields[groupField]))
	session, sessionErr := strconv.Atoi(string(fields[sessionField]))
	started, startedErr := strconv.ParseInt(string(fields[startedField]), 10, 64)
	if errors.Join(parentErr, groupErr, sessionErr, startedErr) != nil {
		return member{}, false
	}
	return member{
		parent: parent, group: group, session: session, started: started,
		spent: ticksIn(fields[spentField:]), reaped: ticksIn(fields[reapedField:]),
	}, true
}

func ticksIn(fields [][]byte) time.Duration {
	user, _ := strconv.ParseInt(string(fields[0]), 10, 64)
	system, _ := strconv.ParseInt(string(fields[1]), 10, 64)
	return time.Duration(user+system) * tick
}

func markIn(variables []byte) string {
	prefix := []byte(markVariable + "=")
	for entry := range bytes.SplitSeq(variables, []byte{0}) {
		if name, isMark := bytes.CutPrefix(entry, prefix); isMark {
			return string(name)
		}
	}
	return ""
}

func weigh(process member) (member, bool) {
	details, err := fs.ReadFile(os.DirFS("/proc"), strconv.Itoa(process.id)+"/statm")
	if err != nil {
		return process, false
	}
	fields := bytes.Fields(details)
	if len(fields) <= sharedField {
		return process, false
	}
	resident, _ := strconv.ParseInt(string(fields[residentField]), 10, 64)
	shared, _ := strconv.ParseInt(string(fields[sharedField]), 10, 64)
	process.memory = max(0, resident-shared) * int64(os.Getpagesize())
	return process, true
}
