package processes

import (
	"errors"
	"fmt"
	"os/exec"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

type Tree struct {
	job    windows.Handle
	closed sync.Once
}

func Prepare(*exec.Cmd) {}

func Follow(command *exec.Cmd, _ string, _ func(map[int]int64)) (*Tree, error) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return nil, fmt.Errorf("create a job: %w", err)
	}
	opened := &Tree{job: job}
	limits := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	limits.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	_, err = windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits)))
	if err != nil {
		opened.Close()
		return nil, fmt.Errorf("limit a job: %w", err)
	}
	var refused error
	err = command.Process.WithHandle(func(process uintptr) {
		refused = windows.AssignProcessToJobObject(job, windows.Handle(process))
	})
	if err := errors.Join(err, refused); err != nil {
		opened.Close()
		return nil, fmt.Errorf("add the agent to a job: %w", err)
	}
	return opened, nil
}

func (t *Tree) Look() {}

func (t *Tree) Terminate() {
	_ = windows.TerminateJobObject(t.job, 1)
}

func (t *Tree) Kill() {
	_ = windows.TerminateJobObject(t.job, 1)
}

func (t *Tree) Close() {
	t.closed.Do(func() { _ = windows.CloseHandle(t.job) })
}

func KillLeftovers(string, map[int]int64) {}
