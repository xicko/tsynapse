package processes

import (
	"fmt"
	"io/fs"
	"os"
	"strings"

	"golang.org/x/sys/unix"
)

func listRunning() (map[int]running, error) {
	listed, err := listProcesses(false)
	if err != nil {
		return nil, err
	}
	found := make(map[int]running, len(listed))
	for _, process := range listed {
		process, _ = weigh(process)
		found[process.id] = running{
			name: nameOf(process.id), parent: process.parent, isOwn: isOwn(process.id),
			started: process.started, spent: process.spent, memory: process.memory,
		}
	}
	return found, nil
}

func isOwn(id int) bool {
	var status unix.Stat_t
	return unix.Stat(fmt.Sprintf("/proc/%d", id), &status) == nil && int(status.Uid) == os.Geteuid()
}

func startOf(id int) (int64, bool) {
	details, err := fs.ReadFile(os.DirFS("/proc"), fmt.Sprintf("%d/stat", id))
	if err != nil {
		return 0, false
	}
	process, isRunning := parseStat(details)
	return process.started, isRunning
}

func nameOf(id int) string {
	if path, err := os.Readlink(fmt.Sprintf("/proc/%d/exe", id)); err == nil {
		return programAt(path)
	}
	title, _ := fs.ReadFile(os.DirFS("/proc"), fmt.Sprintf("%d/comm", id))
	name, _, _ := strings.Cut(strings.TrimSpace(string(title)), " ")
	return name
}
