package nodelink

type AgentApproval struct {
	ID        string `json:"id"`
	SessionID string `json:"sessionId"`
	Run       int64  `json:"run"`
	Tool      string `json:"tool"`
	Summary   string `json:"summary"`

	AnswerSeconds int64 `json:"answerSeconds,omitempty"`
	Repeatable    bool  `json:"repeatable,omitempty"`

	Kind      string          `json:"kind,omitempty"`
	Questions []AgentQuestion `json:"questions,omitempty"`

	Helper *AgentHelperName `json:"helper,omitempty"`

	Command *AgentShellCommand `json:"command,omitempty"`

	Dangers []string `json:"dangers,omitempty"`
}

type AgentShellCommand struct {
	Line       string `json:"line"`
	Repository string `json:"repository,omitempty"`
	Main       string `json:"main"`
	Folder     string `json:"folder"`
}

type AgentDecision struct {
	Allowed    bool   `json:"allowed"`
	Reason     string `json:"reason,omitempty"`
	Expired    bool   `json:"expired,omitempty"`
	ForSession bool   `json:"forSession,omitempty"`

	Answers []AgentAnswer `json:"answers,omitempty"`
}
