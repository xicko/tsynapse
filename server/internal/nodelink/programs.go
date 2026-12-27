package nodelink

const (
	MethodRunningPrograms = "terminal.running_programs"
	MethodEndProgram      = "terminal.end_program"

	MostRunningPrograms = 20
	LongestProgramName  = 100
)

type RunningPrograms struct {
	Items   []RunningProgram `json:"items"`
	OwnOnly bool             `json:"ownOnly,omitempty"`
}

type RunningProgram struct {
	Name        string  `json:"name"`
	Processes   int     `json:"processes"`
	Percent     float64 `json:"percent"`
	MemoryBytes int64   `json:"memoryBytes"`
	CanEnd      bool    `json:"canEnd,omitempty"`
}

type EndProgram struct {
	Name  string `json:"name"`
	Force bool   `json:"force,omitempty"`
}

type ProgramEnded struct {
	Left int `json:"left"`
}
