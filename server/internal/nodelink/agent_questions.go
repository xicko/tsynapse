package nodelink

const (
	AgentAsksQuestion = "question"
	AgentAsksPlan     = "plan"
)

type AgentQuestion struct {
	Title    string        `json:"title,omitempty"`
	Text     string        `json:"text"`
	Choices  []AgentChoice `json:"choices,omitempty"`
	Multiple bool          `json:"multiple,omitempty"`

	TakesAttachments bool `json:"takesAttachments,omitempty"`
}

type AgentChoice struct {
	Label       string `json:"label"`
	Description string `json:"description,omitempty"`
}

type AgentAnswer struct {
	Choices []int64 `json:"choices,omitempty"`
	Text    string  `json:"text,omitempty"`

	Attachments []AgentAttachment `json:"attachments,omitempty"`
}
