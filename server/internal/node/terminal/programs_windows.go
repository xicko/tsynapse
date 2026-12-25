package terminal

import (
	"cmp"
	"path/filepath"
	"slices"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	listedProcesses = 64
	longestPath     = 1024
	unknownProgram  = "a program"
)

type jobProcesses struct {
	assigned uint32
	listed   uint32
	ids      [listedProcesses]uintptr
}

func (c *directConsole) others() []uint32 {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if c.closed {
		return nil
	}
	shell, err := windows.GetProcessId(c.process)
	if err != nil {
		return nil
	}
	var found jobProcesses
	_ = windows.QueryInformationJobObject(c.job, windows.JobObjectBasicProcessIdList,
		uintptr(unsafe.Pointer(&found)), uint32(unsafe.Sizeof(found)), nil)
	var others []uint32
	for _, id := range found.ids[:min(found.listed, listedProcesses)] {
		if uint32(id) != shell {
			others = append(others, uint32(id))
		}
	}
	return others
}

func (c *directConsole) running() string {
	others := c.others()
	if len(others) == 0 {
		return ""
	}
	return cmp.Or(programName(slices.Max(others)), unknownProgram)
}

func (c *directConsole) hasOthers() bool {
	return len(c.others()) > 0
}

func programName(process uint32) string {
	opened, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, process)
	if err != nil {
		return ""
	}
	defer func() { _ = windows.CloseHandle(opened) }()
	path := make([]uint16, longestPath)
	size := uint32(len(path))
	if err := windows.QueryFullProcessImageName(opened, 0, &path[0], &size); err != nil {
		return ""
	}
	name := filepath.Base(windows.UTF16ToString(path[:size]))
	return strings.TrimSuffix(name, ".exe")
}
