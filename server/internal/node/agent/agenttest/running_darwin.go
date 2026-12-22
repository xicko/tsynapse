package agenttest

import "golang.org/x/sys/unix"

const zombie = 5

func IsRunning(process int) bool {
	details, err := unix.SysctlKinfoProc("kern.proc.pid", process)
	return err == nil && int(details.Proc.P_pid) == process && details.Proc.P_stat != zombie
}
