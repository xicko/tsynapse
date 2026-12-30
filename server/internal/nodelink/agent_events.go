package nodelink

import "time"

type AgentEvent struct {
	Number      int64      `json:"number"`
	Run         int64      `json:"run"`
	Kind        string     `json:"kind"`
	Text        string     `json:"text,omitempty"`
	Tool        string     `json:"tool,omitempty"`
	Detail      string     `json:"detail,omitempty"`
	State       string     `json:"state,omitempty"`
	ResumeToken string     `json:"resumeToken,omitempty"`
	ApprovalID  string     `json:"approvalId,omitempty"`
	Interrupted bool       `json:"interrupted,omitempty"`
	Overloaded  bool       `json:"overloaded,omitempty"`
	WaitsUntil  *time.Time `json:"waitsUntil,omitempty"`
	Background  *int64     `json:"background,omitempty"`
	Attachments []string   `json:"attachments,omitempty"`
	MessageID   string     `json:"messageId,omitempty"`
	At          time.Time  `json:"at"`

	Call    string        `json:"call,omitempty"`
	Action  string        `json:"action,omitempty"`
	About   string        `json:"about,omitempty"`
	Changes []AgentChange `json:"changes,omitempty"`
	Room    *AgentRoom    `json:"room,omitempty"`

	Settings *AgentSettings `json:"settings,omitempty"`
	Running  *AgentRunning  `json:"running,omitempty"`
	Acting   *AgentActing   `json:"acting,omitempty"`
	Tasks    *AgentTasks    `json:"tasks,omitempty"`
	Goal     *AgentGoal     `json:"goal,omitempty"`
	Loops    *AgentLoops    `json:"loops,omitempty"`
	SetsLoop *AgentLoop     `json:"setsLoop,omitempty"`
	IsTask   bool           `json:"isTask,omitempty"`

	HelperID string       `json:"helperId,omitempty"`
	Helper   *AgentHelper `json:"helper,omitempty"`

	Place *AgentAnswerPlace `json:"place,omitempty"`
	Said  *AgentPromptPlace `json:"said,omitempty"`

	Names []AgentNamedFile `json:"names,omitempty"`

	Unknown *AgentUnknown `json:"unknown,omitempty"`

	SuggestedMessage string `json:"suggestedMessage,omitempty"`
	SuggestedTitle   string `json:"suggestedTitle,omitempty"`

	ChecksAgain bool `json:"checksAgain,omitempty"`
}

type AgentEvents struct {
	SessionID string       `json:"sessionId"`
	Events    []AgentEvent `json:"events"`
}

type AgentReceipt struct {
	LastEvent int64 `json:"lastEvent"`
}
