package processes

import (
	"errors"
	"fmt"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	firstTable = 512 << 10
	mostTable  = 64 << 20
	mostIDs    = 4096
	jobTick    = 100
)

type Snapshot struct {
	memory map[uintptr]int64
}

type jobAccount struct {
	user             int64
	system           int64
	userThisPeriod   int64
	systemThisPeriod int64
	pageFaults       uint32
	processes        uint32
	activeProcesses  uint32
	endedProcesses   uint32
}

type jobProcesses struct {
	assigned uint32
	listed   uint32
	ids      [mostIDs]uintptr
}

func Look() (Snapshot, error) {
	for size := uint32(firstTable); size <= mostTable; size *= 2 {
		table := make([]uint64, size/8)
		err := windows.NtQuerySystemInformation(windows.SystemProcessInformation, unsafe.Pointer(&table[0]), size, nil)
		if errors.Is(err, windows.STATUS_INFO_LENGTH_MISMATCH) {
			continue
		}
		if err != nil {
			return Snapshot{}, fmt.Errorf("list processes: %w", err)
		}
		return Snapshot{memory: memoryIn(table, size)}, nil
	}
	return Snapshot{}, errors.New("list processes: there are too many")
}

func memoryIn(table []uint64, size uint32) map[uintptr]int64 {
	memory := map[uintptr]int64{}
	smallest := uint32(unsafe.Sizeof(windows.SYSTEM_PROCESS_INFORMATION{}))
	for offset := uint32(0); offset+smallest <= size; {
		listed := (*windows.SYSTEM_PROCESS_INFORMATION)(unsafe.Add(unsafe.Pointer(&table[0]), offset))
		memory[listed.UniqueProcessID] = listed.WorkingSetPrivateSize
		if listed.NextEntryOffset == 0 {
			break
		}
		offset += listed.NextEntryOffset
	}
	return memory
}

func (t *Tree) Measure(seen Snapshot) Use {
	var account jobAccount
	if err := t.ask(windows.JobObjectBasicAccountingInformation, unsafe.Pointer(&account), unsafe.Sizeof(account)); err != nil {
		return Use{}
	}
	used := Use{Processor: time.Duration(account.user+account.system) * jobTick, Processes: int(account.activeProcesses)}
	for _, id := range t.ids() {
		used.Memory += seen.memory[id]
	}
	return used
}

func (t *Tree) Members(Snapshot) []Member {
	var members []Member
	for _, id := range t.ids() {
		members = append(members, Member{ID: int(id)})
	}
	return members
}

func (t *Tree) ids() []uintptr {
	var listed jobProcesses
	err := t.ask(windows.JobObjectBasicProcessIdList, unsafe.Pointer(&listed), unsafe.Sizeof(listed))
	if err != nil && !errors.Is(err, windows.ERROR_MORE_DATA) {
		return nil
	}
	return listed.ids[:min(listed.listed, mostIDs)]
}

func (t *Tree) ask(question int32, answer unsafe.Pointer, size uintptr) error {
	return windows.QueryInformationJobObject(t.job, question, uintptr(answer), uint32(size), nil)
}
