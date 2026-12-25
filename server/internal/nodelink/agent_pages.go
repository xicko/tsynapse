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

type ShowPageAsk struct {
	Title string `json:"title,omitempty" jsonschema:"what the card in the chat says. Without it, the title of the page"`
	Path  string `json:"path,omitempty" jsonschema:"an HTML file in the folder of this session"`
	HTML  string `json:"html,omitempty" jsonschema:"the whole page, instead of a path"`
}

type AgentPageShown struct {
	Title        string `json:"title,omitempty"`
	AttachmentID string `json:"attachmentId"`
}
