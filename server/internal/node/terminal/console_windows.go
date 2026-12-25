package terminal

import (
	"errors"
	"fmt"
	"math"
	"os"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	hangupPatience = 2 * time.Second
	forcedExitCode = 1
	unknownExit    = -1
)

type directConsole struct {
	process windows.Handle
	job     windows.Handle
	input   *os.File
	output  *os.File
	hangup  func()

	mutex  sync.Mutex
	pseudo windows.Handle
	closed bool
}

func supported() error {
	if err := windows.NewLazySystemDLL("kernel32.dll").NewProc("CreatePseudoConsole").Find(); err != nil {
		return errors.New("terminals need Windows 10 version 1809 or later")
	}
	return nil
}

func startDirect(plan launch, initial size) (console, error) {
	pseudo, input, output, err := openPseudoConsole(initial)
	if err != nil {
		return nil, err
	}
	created := &directConsole{pseudo: pseudo, input: input, output: output}
	created.hangup = sync.OnceFunc(created.closePseudoConsole)
	if err := created.launch(plan); err != nil {
		created.close()
		return nil, err
	}
	return created, nil
}

func openPseudoConsole(initial size) (windows.Handle, *os.File, *os.File, error) {
	var childInput, input, output, childOutput, pseudo windows.Handle
	if err := windows.CreatePipe(&childInput, &input, nil, 0); err != nil {
		return 0, nil, nil, fmt.Errorf("create the input pipe: %w", err)
	}
	defer func() { _ = windows.CloseHandle(childInput) }()
	if err := windows.CreatePipe(&output, &childOutput, nil, 0); err != nil {
		_ = windows.CloseHandle(input)
		return 0, nil, nil, fmt.Errorf("create the output pipe: %w", err)
	}
	defer func() { _ = windows.CloseHandle(childOutput) }()
	if err := windows.CreatePseudoConsole(coordinates(initial), childInput, childOutput, 0, &pseudo); err != nil {
		_ = windows.CloseHandle(input)
		_ = windows.CloseHandle(output)
		return 0, nil, nil, fmt.Errorf("create the pseudo-console: %w", err)
	}
	return pseudo, os.NewFile(uintptr(input), "terminal-input"), os.NewFile(uintptr(output), "terminal-output"), nil
}

func (c *directConsole) launch(plan launch) error {
	job, err := createJob()
	if err != nil {
		return err
	}
	c.job = job
	process, err := createSuspended(plan, c.pseudo)
	if err != nil {
		return err
	}
	c.process = process.Process
	defer func() { _ = windows.CloseHandle(process.Thread) }()
	if err := windows.AssignProcessToJobObject(job, process.Process); err != nil {
		_ = windows.TerminateProcess(process.Process, forcedExitCode)
		return fmt.Errorf("group the shell's processes: %w", err)
	}
	if _, err := windows.ResumeThread(process.Thread); err != nil {
		return fmt.Errorf("resume the shell: %w", err)
	}
	return nil
}

func createJob() (windows.Handle, error) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return 0, fmt.Errorf("create a job object: %w", err)
	}
	var limits windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	limits.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	_, err = windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits)))
	if err != nil {
		_ = windows.CloseHandle(job)
		return 0, fmt.Errorf("limit the job object: %w", err)
	}
	return job, nil
}

func createSuspended(plan launch, pseudo windows.Handle) (windows.ProcessInformation, error) {
	var process windows.ProcessInformation
	attributes, err := windows.NewProcThreadAttributeList(1)
	if err != nil {
		return process, fmt.Errorf("prepare the shell's attributes: %w", err)
	}
	defer attributes.Delete()
	attached := *(*unsafe.Pointer)(unsafe.Pointer(&pseudo))
	if err := attributes.Update(windows.PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE, attached, unsafe.Sizeof(pseudo)); err != nil {
		return process, fmt.Errorf("attach the pseudo-console: %w", err)
	}
	program, err := windows.UTF16PtrFromString(plan.path)
	if err != nil {
		return process, fmt.Errorf("encode the shell's path: %w", err)
	}
	commandLine, err := windows.UTF16PtrFromString(windows.ComposeCommandLine(plan.arguments))
	if err != nil {
		return process, fmt.Errorf("encode the shell's arguments: %w", err)
	}
	directory, err := windows.UTF16PtrFromString(plan.directory)
	if err != nil {
		return process, fmt.Errorf("encode the directory: %w", err)
	}
	environment, err := environmentBlock(plan.environment)
	if err != nil {
		return process, err
	}
	startup := windows.StartupInfoEx{ProcThreadAttributeList: attributes.List()}
	startup.Cb = uint32(unsafe.Sizeof(startup))
	startup.Flags = windows.STARTF_USESTDHANDLES
	flags := uint32(windows.CREATE_SUSPENDED | windows.CREATE_UNICODE_ENVIRONMENT | windows.EXTENDED_STARTUPINFO_PRESENT)
	if err := windows.CreateProcess(program, commandLine, nil, nil, false, flags, &environment[0], directory, &startup.StartupInfo, &process); err != nil {
		return process, fmt.Errorf("create the shell's process: %w", err)
	}
	return process, nil
}

func environmentBlock(variables []string) ([]uint16, error) {
	var block []uint16
	for _, variable := range variables {
		encoded, err := windows.UTF16FromString(variable)
		if err != nil {
			return nil, fmt.Errorf("encode the environment: %w", err)
		}
		block = append(block, encoded...)
	}
	if len(block) == 0 {
		block = append(block, 0)
	}
	return append(block, 0), nil
}

func coordinates(of size) windows.Coord {
	return windows.Coord{X: int16(min(of.columns, math.MaxInt16)), Y: int16(min(of.rows, math.MaxInt16))}
}

func (c *directConsole) read(buffer []byte) (int, error) {
	return c.output.Read(buffer)
}

func (c *directConsole) write(input []byte) {
	_, _ = c.input.Write(input)
}

func (c *directConsole) resize(to size) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if !c.closed {
		_ = windows.ResizePseudoConsole(c.pseudo, coordinates(to))
	}
}

func (c *directConsole) wait() int {
	var code uint32
	if _, err := windows.WaitForSingleObject(c.process, windows.INFINITE); err != nil {
		return unknownExit
	}
	if err := windows.GetExitCodeProcess(c.process, &code); err != nil {
		return unknownExit
	}
	return int(code)
}

func (c *directConsole) end() bool {
	hungUp := make(chan struct{})
	go func() {
		defer close(hungUp)
		c.hangup()
	}()
	select {
	case <-hungUp:
	case <-time.After(hangupPatience):
	}
	return windows.TerminateJobObject(c.job, forcedExitCode) == nil
}

func (c *directConsole) leader() int {
	return 0
}

func (c *directConsole) holds(int) bool {
	return false
}

func (c *directConsole) closePseudoConsole() {
	c.mutex.Lock()
	c.closed = true
	c.mutex.Unlock()
	windows.ClosePseudoConsole(c.pseudo)
}

func (c *directConsole) close() {
	c.hangup()
	_ = c.input.Close()
	_ = c.output.Close()
	if c.job != 0 {
		_ = windows.CloseHandle(c.job)
	}
	if c.process != 0 {
		_ = windows.CloseHandle(c.process)
	}
}
