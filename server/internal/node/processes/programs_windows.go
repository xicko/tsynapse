package processes

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/windows"
)

const program = ".exe"

func listRunning() (map[int]running, error) {
	found := map[int]running{}
	var session uint32
	if err := windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &session); err != nil {
		return nil, fmt.Errorf("read the session of this account: %w", err)
	}
	err := eachProcess(func(listed *windows.SYSTEM_PROCESS_INFORMATION) {
		if listed.UniqueProcessID == 0 {
			return
		}
		name := listed.ImageName.String()
		if extension := filepath.Ext(name); strings.EqualFold(extension, program) {
			name = strings.TrimSuffix(name, extension)
		}
		found[int(listed.UniqueProcessID)] = running{
			name: name, parent: int(listed.InheritedFromUniqueProcessID), isOwn: listed.SessionID == session,
			started: listed.CreateTime, memory: listed.WorkingSetPrivateSize,
			spent: time.Duration(listed.UserTime+listed.KernelTime) * jobTick,
		}
	})
	return found, err
}

func markOf(int) string { return "" }
