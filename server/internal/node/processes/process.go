package processes

import "os"

type Process struct {
	ID      int   `json:"id"`
	Started int64 `json:"started"`
}

func Own() Process { return ProcessOf(os.Getpid()) }

func ProcessOf(id int) Process {
	started, isRunning := startOf(id)
	if !isRunning {
		return Process{}
	}
	return Process{ID: id, Started: started}
}

func (p Process) Runs() bool {
	return p.ID > 0 && ProcessOf(p.ID) == p
}

func (p Process) IsPaused() bool {
	return p.ID > 0 && isStopped(p.ID) && p.Runs()
}
