package nodelink

import (
	"encoding/json"
	"time"
)

const (
	MethodAgentCrew     = "agent.crew"
	MethodAgentCrewRole = "agent.crewRole"
)

const (
	CrewNone    = "none"
	CrewManager = "manager"
	CrewWorker  = "worker"
)

const (
	CrewListComputers  = "list_computers"
	CrewListWorkers    = "list_workers"
	CrewStartWorker    = "start_worker"
	CrewMessageWorker  = "message_worker"
	CrewReadWorker     = "read_worker"
	CrewWaitForWorkers = "wait_for_workers"
	CrewStopWorker     = "stop_worker"
	CrewMessageManager = "message_manager"
	CrewNameWork       = "name_work"
)

const (
	LongestCrewWait    = 4 * time.Minute
	LongestCrewCall    = LongestCrewWait + time.Minute
	LongestCommandCall = LongestCommand + 2*time.Minute
)

type AgentCrewAsk struct {
	SessionID string          `json:"sessionId"`
	Run       int64           `json:"run"`
	Tool      string          `json:"tool"`
	Arguments json.RawMessage `json:"arguments,omitempty"`

	ApprovalID string `json:"approvalId,omitempty"`
}

type AgentCrewAnswer struct {
	Text    string `json:"text"`
	Shown   string `json:"shown,omitempty"`
	Picture []byte `json:"picture,omitempty"`
	Failed  bool   `json:"failed,omitempty"`

	Question  *AgentCrewQuestion `json:"question,omitempty"`
	Recipient *AgentRecipient    `json:"recipient,omitempty"`
}

type AgentCrewQuestion struct {
	Title string `json:"title"`
	Text  string `json:"text"`

	Repeatable bool `json:"repeatable,omitempty"`
}

type AgentCrewRole struct {
	SessionID     string `json:"sessionId"`
	Run           int64  `json:"run"`
	Role          string `json:"role"`
	Phones        bool   `json:"phones,omitempty"`
	Devices       bool   `json:"devices,omitempty"`
	Notifications bool   `json:"notifications,omitempty"`
	Suggests      bool   `json:"suggests,omitempty"`
}

type CrewStart struct {
	Computer    string `json:"computer,omitempty" jsonschema:"only when the task needs a certain computer: its name, as list_computers gives it. Without it, the hub takes the computer with the most room"`
	Task        string `json:"task" jsonschema:"the whole task: the worker knows nothing of this conversation"`
	Name        string `json:"name" jsonschema:"a short name for the worker, such as login page"`
	Agent       string `json:"agent,omitempty" jsonschema:"claude or codex. Without it, the same as you"`
	Branch      string `json:"branch,omitempty" jsonschema:"the branch that its worktree begins from. Without it, the branch that the main folder is on. When you name a branch and no computer, the hub takes a computer that has the branch"`
	Model       string `json:"model,omitempty" jsonschema:"only when the owner asked for a certain model"`
	Effort      string `json:"effort,omitempty" jsonschema:"only when the owner asked for a certain effort"`
	Permissions string `json:"permissions,omitempty" jsonschema:"read_only, ask, edit or auto. It never gets more than you have"`
}

type CrewMessage struct {
	Worker string `json:"worker" jsonschema:"the id or the name of the worker"`
	Text   string `json:"text" jsonschema:"what you want to tell it"`
	Name   string `json:"name,omitempty" jsonschema:"a short new name for the worker, only when this is another task than its name says"`
}

type CrewRead struct {
	Worker   string `json:"worker" jsonschema:"the id or the name of the worker"`
	Messages int    `json:"messages,omitempty" jsonschema:"how many of its last messages, 1 to 20. Without it, only the last one"`
}

type CrewWait struct {
	Seconds int `json:"seconds,omitempty" jsonschema:"how long to wait at most, up to 240"`
}

type CrewStop struct {
	Worker string `json:"worker" jsonschema:"the id or the name of the worker"`
}

type CrewReport struct {
	Text string `json:"text" jsonschema:"your question or what the manager should know"`
}

type CrewWork struct {
	What string `json:"what" jsonschema:"a few words, such as repair the login page"`
}
