package agent

import (
	"errors"
	"fmt"
	"os/exec"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

type member struct{}

type tree struct {
	job    windows.Handle
	closed sync.Once
}

func prepareTree(*exec.Cmd) {}

func openTree(command *exec.Cmd, _ string) (*tree, error) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return nil, fmt.Errorf("create a job: %w", err)
	}
	opened := &tree{job: job}
	limits := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	limits.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	_, err = windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits)))
	if err != nil {
		opened.close()
		return nil, fmt.Errorf("limit a job: %w", err)
	}
	var refused error
	err = command.Process.WithHandle(func(process uintptr) {
		refused = windows.AssignProcessToJobObject(job, windows.Handle(process))
	})
	if err := errors.Join(err, refused); err != nil {
		opened.close()
		return nil, fmt.Errorf("add the agent to a job: %w", err)
	}
	return opened, nil
}

func (t *tree) members([]member) []member {
	return nil
}

func (t *tree) terminate() {
	_ = windows.TerminateJobObject(t.job, 1)
}

func (t *tree) kill([]member) {
	_ = windows.TerminateJobObject(t.job, 1)
}

func (t *tree) close() {
	t.closed.Do(func() { _ = windows.CloseHandle(t.job) })
}

func killLeftovers(string) {}
