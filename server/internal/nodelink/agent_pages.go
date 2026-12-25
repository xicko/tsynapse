package nodelink

const (
	MethodAgentPage = "agent.page"

	ShowPage = "show_page"

	PageLimit = 4 << 20
)

type AgentPageWanted struct {
	Directory string `json:"directory"`
	Address   string `json:"address"`
	Known     string `json:"known,omitempty"`
}

type AgentPageFound struct {
	AttachmentID string `json:"attachmentId,omitempty"`
	Unchanged    bool   `json:"unchanged,omitempty"`
}

type AgentPageShown struct {
	Title        string `json:"title,omitempty"`
	AttachmentID string `json:"attachmentId"`
}
