package power

import (
	"context"
	"errors"
	"fmt"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	plannedByPerson = 0x80000000

	capabilitiesSize = 76
	firstSleepState  = 3
	lastSleepState   = 5
)

var (
	powerLibrary    = windows.NewLazySystemDLL("powrprof.dll")
	setSuspendState = powerLibrary.NewProc("SetSuspendState")
	getCapabilities = powerLibrary.NewProc("GetPwrCapabilities")

	advancedLibrary  = windows.NewLazySystemDLL("advapi32.dll")
	initiateShutdown = advancedLibrary.NewProc("InitiateShutdownW")

	userLibrary     = windows.NewLazySystemDLL("user32.dll")
	lockWorkStation = userLibrary.NewProc("LockWorkStation")
)

type windowsHere struct{}

func thisComputer() computer {
	return pc{system: windowsHere{}}
}

func (windowsHere) Sleeps() bool {
	var capabilities [capabilitiesSize]byte
	done, _, _ := getCapabilities.Call(uintptr(unsafe.Pointer(&capabilities)))
	if byte(done) == 0 {
		return false
	}
	for _, state := range capabilities[firstSleepState : lastSleepState+1] {
		if state != 0 {
			return true
		}
	}
	return false
}

func (windowsHere) Suspend() error {
	if err := allowShutdown(); err != nil {
		return err
	}
	const hibernate, force, withoutWakeEvents = 0, 0, 0
	if done, _, err := setSuspendState.Call(hibernate, force, withoutWakeEvents); byte(done) == 0 {
		return err
	}
	return nil
}

func (windowsHere) Shutdown(flags uint32) uint32 {
	if err := allowShutdown(); err != nil {
		return codeDenied
	}
	const thisMachine, message, grace = 0, 0, 0
	code, _, _ := initiateShutdown.Call(thisMachine, message, grace, uintptr(flags), plannedByPerson)
	return uint32(code)
}

func allowShutdown() error {
	name, err := windows.UTF16PtrFromString("SeShutdownPrivilege")
	if err != nil {
		return err
	}
	var token windows.Token
	if err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_ADJUST_PRIVILEGES|windows.TOKEN_QUERY, &token); err != nil {
		return fmt.Errorf("open the rights of the node: %w", err)
	}
	defer func() { _ = token.Close() }()
	wanted := windows.Tokenprivileges{PrivilegeCount: 1}
	wanted.Privileges[0].Attributes = windows.SE_PRIVILEGE_ENABLED
	if err := windows.LookupPrivilegeValue(nil, name, &wanted.Privileges[0].Luid); err != nil {
		return fmt.Errorf("look up the right to shut down: %w", err)
	}
	if err := windows.AdjustTokenPrivileges(token, false, &wanted, 0, nil, nil); err != nil {
		return fmt.Errorf("turn on the right to shut down: %w", err)
	}
	return nil
}

func (windowsHere) EndPrograms() (int, error) {
	seat, err := ownSession()
	if err != nil {
		return 0, err
	}
	if !seat.found {
		return 0, nil
	}
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return 0, err
	}
	defer func() { _ = windows.CloseHandle(snapshot) }()
	ended := 0
	entry := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		if isOfNode(entry.ProcessID) || !isInSession(entry.ProcessID, seat.id) {
			continue
		}
		if endProgram(entry.ProcessID) == nil {
			ended++
		}
	}
	if errors.Is(err, windows.ERROR_NO_MORE_FILES) {
		err = nil
	}
	return ended, err
}

func isOfNode(process uint32) bool {
	return process == 0 || int(process) == os.Getpid() || int(process) == os.Getppid()
}

func isInSession(process, session uint32) bool {
	var actual uint32
	return windows.ProcessIdToSessionId(process, &actual) == nil && actual == session
}

func endProgram(process uint32) error {
	handle, err := windows.OpenProcess(windows.PROCESS_TERMINATE, false, process)
	if err != nil {
		return err
	}
	defer func() { _ = windows.CloseHandle(handle) }()
	return windows.TerminateProcess(handle, 1)
}

func (windowsHere) Desktop() (desktopState, error) {
	seat, err := ownSession()
	return desktopState{IsThere: seat.found, IsLocked: seat.locked}, err
}

func (windowsHere) Lock(ctx context.Context) (finish func(), err error) {
	seat, err := ownSession()
	if err != nil {
		return nil, err
	}
	if !isInSession(windows.GetCurrentProcessId(), seat.id) {
		return lockThroughTask(ctx)
	}
	if done, _, err := lockWorkStation.Call(); done == 0 {
		return nil, err
	}
	return func() {}, nil
}
