package processes

import (
	"context"
	"os/exec"
	"strconv"

	"golang.org/x/sys/windows"
)

const (
	endedByForce = 1
	rightsToEnd  = windows.PROCESS_QUERY_LIMITED_INFORMATION | windows.PROCESS_TERMINATE
)

func stop(ctx context.Context, chosen map[int]running, byForce bool) {
	owner, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return
	}
	var polite []string
	for id, process := range chosen {
		handle, err := windows.OpenProcess(rightsToEnd, false, uint32(id))
		if err != nil {
			continue
		}
		defer func() { _ = windows.CloseHandle(handle) }()
		if started, isKnown := startedAt(handle); !isKnown || started != process.started || !belongsTo(handle, owner.User.Sid) {
			continue
		}
		if byForce {
			_ = windows.TerminateProcess(handle, endedByForce)
		} else {
			polite = append(polite, "/PID", strconv.Itoa(id))
		}
	}
	if len(polite) > 0 {
		ctx, cancel := context.WithTimeout(ctx, taskkillTimeout)
		defer cancel()
		ask := exec.CommandContext(ctx, "taskkill")
		ask.Args = append(ask.Args, polite...)
		_ = ask.Run()
	}
}

func belongsTo(handle windows.Handle, owner *windows.SID) bool {
	var token windows.Token
	if err := windows.OpenProcessToken(handle, windows.TOKEN_QUERY, &token); err != nil {
		return false
	}
	defer func() { _ = token.Close() }()
	user, err := token.GetTokenUser()
	return err == nil && user.User.Sid.Equals(owner)
}

func isStopped(int) bool { return false }

func startOf(id int) (int64, bool) {
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(id))
	if err != nil {
		return 0, false
	}
	defer func() { _ = windows.CloseHandle(handle) }()
	return startedAt(handle)
}

func startedAt(handle windows.Handle) (int64, bool) {
	var created, ended, inKernel, inProgram windows.Filetime
	if err := windows.GetProcessTimes(handle, &created, &ended, &inKernel, &inProgram); err != nil {
		return 0, false
	}
	hasEnded := ended.HighDateTime != 0 || ended.LowDateTime != 0
	return int64(created.HighDateTime)<<32 | int64(created.LowDateTime), !hasEnded
}
