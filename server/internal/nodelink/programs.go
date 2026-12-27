package nodelink

const (
	MethodRunningPrograms = "terminal.running_programs"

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
}
