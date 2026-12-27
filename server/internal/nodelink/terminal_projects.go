package nodelink

const MethodTerminalProjects = "terminal.projects"

const (
	MostProjects     = 40
	MostProjectTasks = 400
)

type ProjectTask struct {
	Name string `json:"name"`
	Line string `json:"line"`
	Does string `json:"does,omitempty"`
}

type TerminalProject struct {
	Folder string        `json:"folder"`
	Tasks  []ProjectTask `json:"tasks"`
}

type TerminalProjects struct {
	Projects []TerminalProject `json:"projects"`
	Complete bool              `json:"complete"`
}
