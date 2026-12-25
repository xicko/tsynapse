package throttle

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
	"unsafe"

	"github.com/shirou/gopsutil/v4/process"
	"golang.org/x/sys/windows"

	"github.com/xicko/tsynapse/server/internal/node/processes"
)

const (
	rateEnabled = 0x1
	rateHardCap = 0x4
	wholeRate   = 10_000
	jobTick     = 100
	suspendPace = 20 * time.Millisecond
	suspendMost = 50
)

type cpuRate struct {
	flags uint32
	rate  uint32
}

type jobTimes struct {
	user             int64
	system           int64
	userThisPeriod   int64
	systemThisPeriod int64
	pageFaults       uint32
	processes        uint32
	activeProcesses  uint32
	endedProcesses   uint32
}

type jobWay struct {
	logger *slog.Logger
	all    windows.Handle
	caps   *caps
}

type projectJob struct {
	job windows.Handle
}

type jobSeat struct {
	way       *jobWay
	project   string
	tree      *processes.Tree
	suspended map[int]struct{}
}

func waysOf(_ string, logger *slog.Logger) (first, spare way) {
	all, err := openJob()
	if err != nil {
		logger.Warn("agents cannot be limited on this computer", "error", err)
		return nil, nil
	}
	return &jobWay{logger: logger, all: all, caps: newCaps(logger)}, nil
}

func InTurns(logger *slog.Logger) *Throttle { return New(Agents, logger) }

func openJob() (windows.Handle, error) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return 0, fmt.Errorf("create a job: %w", err)
	}
	limits := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	limits.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_PRIORITY_CLASS
	limits.BasicLimitInformation.PriorityClass = windows.BELOW_NORMAL_PRIORITY_CLASS
	if err := tell(job, windows.JobObjectExtendedLimitInformation, unsafe.Pointer(&limits), unsafe.Sizeof(limits)); err != nil {
		return 0, errors.Join(fmt.Errorf("lower the priority of a job: %w", err), windows.CloseHandle(job))
	}
	return job, nil
}

func tell(job windows.Handle, kind uint32, wanted unsafe.Pointer, size uintptr) error {
	_, err := windows.SetInformationJobObject(job, kind, uintptr(wanted), uint32(size))
	return err
}

func capJob(job windows.Handle, processors float64) error {
	wanted := cpuRate{}
	if processors != noCap {
		share := processors / float64(processes.Processors())
		wanted = cpuRate{flags: rateEnabled | rateHardCap, rate: uint32(max(1, min(wholeRate, share*wholeRate)))}
	}
	return tell(job, windows.JobObjectCpuRateControlInformation, unsafe.Pointer(&wanted), unsafe.Sizeof(wanted))
}

func (w *jobWay) isApproximate() bool { return false }

func (w *jobWay) limit(_ context.Context, percent int) error {
	processors := float64(noCap)
	if percent < Unlimited {
		processors = float64(processes.Processors()*percent) / Unlimited
	}
	if err := capJob(w.all, processors); err != nil {
		return fmt.Errorf("limit the job of the agents: %w", err)
	}
	w.caps.set(percent)
	return nil
}

func (w *jobWay) enter(_ context.Context, project, _ string, id int) (seat, error) {
	opened, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(id))
	if err != nil {
		return nil, fmt.Errorf("open the agent: %w", err)
	}
	defer func() { _ = windows.CloseHandle(opened) }()
	if err := windows.AssignProcessToJobObject(w.all, opened); err != nil {
		return nil, fmt.Errorf("add the agent to the job of all agents: %w", err)
	}
	joined, err := w.caps.join(project, func() (projectShare, error) {
		job, err := openJob()
		return projectJob{job: job}, err
	})
	if err != nil {
		return nil, err
	}
	taken := &jobSeat{way: w, project: project, suspended: map[int]struct{}{}}
	if shared, isJob := joined.(projectJob); isJob {
		if err := windows.AssignProcessToJobObject(shared.job, opened); err != nil {
			w.logger.Warn("an agent has no part of its project", "error", err)
		}
	}
	return taken, nil
}

func (p projectJob) spent() (time.Duration, error) {
	var told jobTimes
	err := windows.QueryInformationJobObject(p.job, windows.JobObjectBasicAccountingInformation, uintptr(unsafe.Pointer(&told)), uint32(unsafe.Sizeof(told)), nil)
	return time.Duration(told.user+told.system) * jobTick, err
}

func (p projectJob) limit(processors float64) error {
	return capJob(p.job, processors)
}

func (s *jobSeat) follow(tree *processes.Tree) { s.tree = tree }

func (s *jobSeat) hold() {
	if s.tree == nil {
		return
	}
	for range suspendMost {
		isNew := false
		for _, member := range s.tree.Members(processes.Snapshot{}) {
			if _, isSuspended := s.suspended[member.ID]; isSuspended {
				continue
			}
			isNew = true
			if err := (&process.Process{Pid: int32(member.ID)}).Suspend(); err == nil {
				s.suspended[member.ID] = struct{}{}
			}
		}
		if !isNew {
			return
		}
		time.Sleep(suspendPace)
	}
}

func (s *jobSeat) release() {
	for id := range s.suspended {
		if err := (&process.Process{Pid: int32(id)}).Resume(); err != nil {
			s.way.logger.Debug("a process of an agent does not go on after its pause", "error", err)
		}
	}
	clear(s.suspended)
}

func (s *jobSeat) leave() {
	s.release()
	if last, isJob := s.way.caps.leave(s.project).(projectJob); isJob {
		_ = windows.CloseHandle(last.job)
	}
}
