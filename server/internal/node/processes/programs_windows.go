package processes

import (
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/windows"
)

const program = ".exe"

func listRunning() (map[int]running, error) {
	found := map[int]running{}
	err := eachProcess(func(listed *windows.SYSTEM_PROCESS_INFORMATION) {
		if listed.UniqueProcessID == 0 {
			return
		}
		name := listed.ImageName.String()
		if extension := filepath.Ext(name); strings.EqualFold(extension, program) {
			name = strings.TrimSuffix(name, extension)
		}
		found[int(listed.UniqueProcessID)] = running{
			name: name, started: listed.CreateTime, memory: listed.WorkingSetPrivateSize,
			spent: time.Duration(listed.UserTime+listed.KernelTime) * jobTick,
		}
	})
	return found, err
}
