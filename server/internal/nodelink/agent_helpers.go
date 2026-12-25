package nodelink

const (
	AgentHelperKind = "helper"

	HelperWorking  = "working"
	HelperFinished = "finished"
	HelperFailed   = "failed"
	HelperStopped  = "stopped"
)

type AgentHelper struct {
	ID          string `json:"id,omitempty"`
	State       string `json:"state,omitempty"`
	Description string `json:"description,omitempty"`
	Kind        string `json:"kind,omitempty"`
	Task        string `json:"task,omitempty"`
}

type AgentHelperName struct {
	Description string `json:"description,omitempty"`
	Kind        string `json:"kind,omitempty"`
}
