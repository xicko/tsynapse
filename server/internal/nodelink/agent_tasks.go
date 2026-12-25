package nodelink

const (
	TaskPending = "pending"
	TaskWorking = "working"
	TaskDone    = "done"
	TaskRemoved = "removed"
)

type AgentTasks struct {
	Whole bool        `json:"whole,omitempty"`
	Items []AgentTask `json:"items"`
}

type AgentTask struct {
	ID    string `json:"id,omitempty"`
	Text  string `json:"text,omitempty"`
	State string `json:"state,omitempty"`
}
