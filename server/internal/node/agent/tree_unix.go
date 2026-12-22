//go:build darwin || linux

package agent

import (
	"os"
	"os/exec"
	"slices"
	"syscall"
	"time"
)

type member struct {
	id      int
	parent  int
	group   int
	started int64
	marked  bool
}

type tree struct {
	leader member
	marker string
}

func prepareTree(command *exec.Cmd) {
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

func openTree(command *exec.Cmd, marker string) (*tree, error) {
	id := command.Process.Pid
	processes, err := listProcesses(marker)
	if err != nil {
		return nil, err
	}
	for _, process := range processes {
		if process.id == id {
			return &tree{leader: process, marker: marker}, nil
		}
	}
	return &tree{marker: marker}, nil
}

func (t *tree) close() {}

func (t *tree) terminate() {
	if t.leader.id > 0 {
		_ = syscall.Kill(-t.leader.id, syscall.SIGTERM)
	}
}

func (t *tree) kill(before []member) {
	deadline := time.Now().Add(killTimeout)
	for {
		found := t.members(before)
		if len(found) == 0 || time.Now().After(deadline) {
			return
		}
		for _, process := range found {
			_ = syscall.Kill(process.id, syscall.SIGKILL)
		}
		time.Sleep(killInterval)
	}
}

func (t *tree) members(before []member) []member {
	processes, err := listProcesses(t.marker)
	if err != nil {
		return nil
	}
	return related(processes, t.leader, before, os.Getpid())
}

func related(processes []member, leader member, before []member, self int) []member {
	reused := slices.ContainsFunc(processes, func(process member) bool {
		return process.id == leader.id && process.started != leader.started
	})
	known := map[int]bool{}
	for _, process := range processes {
		if process.id == self {
			continue
		}
		inGroup := leader.id > 0 && !reused && process.group == leader.id
		seen := slices.ContainsFunc(before, func(old member) bool {
			return old.id == process.id && old.started == process.started
		})
		if process.marked || inGroup || seen {
			known[process.id] = true
		}
	}
	for grown := true; grown; {
		grown = false
		for _, process := range processes {
			if process.id != self && !known[process.id] && known[process.parent] {
				known[process.id] = true
				grown = true
			}
		}
	}
	var found []member
	for _, process := range processes {
		if known[process.id] {
			found = append(found, process)
		}
	}
	return found
}

func killLeftovers(sessionID string) {
	leftover := &tree{marker: marker(sessionID)}
	leftover.kill(nil)
}
