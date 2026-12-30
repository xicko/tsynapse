package nodelink

import "time"

const (
	MethodAgentAdjust   = "agent.adjust"
	MethodAgentCommands = "agent.commands"
	MethodAgentFiles    = "agent.files"
)

const (
	AgentOffersSettings = "settings"
	AgentOffersRoom     = "room"
	AgentOffersCommands = "commands"
	AgentOffersFiles    = "files"
	AgentOffersAuto     = "auto"
)

const (
	AgentModelHasNoAuto   = "model"
	AgentProgramHasNoAuto = "program"
	AgentRefusesAuto      = "refused"
	AgentGuardsSteps      = "steps"
)

const AgentWithoutEffort = "none"

type AgentAdjust struct {
	SessionID      string `json:"sessionId"`
	Run            int64  `json:"run"`
	Model          string `json:"model,omitempty"`
	Effort         string `json:"effort,omitempty"`
	ApprovalPolicy string `json:"approvalPolicy"`

	Again string `json:"again,omitempty"`
}

type AgentSettings struct {
	Model          string `json:"model,omitempty"`
	Effort         string `json:"effort,omitempty"`
	ApprovalPolicy string `json:"approvalPolicy"`
}

type AgentAdjusted struct {
	Event int64 `json:"event,omitempty"`
}

type AgentRunning struct {
	Model  string `json:"model"`
	Effort string `json:"effort,omitempty"`
}

type AgentActing struct {
	Policy  string `json:"policy"`
	Because string `json:"because,omitempty"`
}

type AgentRoom struct {
	Used int64 `json:"used"`
	Size int64 `json:"size"`
}

type AgentLimit struct {
	Name          string     `json:"name"`
	Used          float64    `json:"used"`
	ResetsAt      *time.Time `json:"resetsAt,omitempty"`
	WindowMinutes int64      `json:"windowMinutes,omitempty"`
}

type AgentCommandsWanted struct {
	Provider  string   `json:"provider"`
	Directory string   `json:"directory"`
	SkillsOff []string `json:"skillsOff,omitempty"`
}

type AgentCommand struct {
	Name   string `json:"name"`
	About  string `json:"about,omitempty"`
	Hint   string `json:"hint,omitempty"`
	Insert string `json:"insert"`
}

type AgentCommands struct {
	Commands []AgentCommand `json:"commands"`
}

type AgentFilesWanted struct {
	Provider  string `json:"provider"`
	Directory string `json:"directory"`
	Query     string `json:"query,omitempty"`
	Limit     int    `json:"limit"`
}

type AgentFile struct {
	Path   string `json:"path"`
	Insert string `json:"insert"`
}

type AgentFiles struct {
	Files    []AgentFile `json:"files"`
	Complete bool        `json:"complete"`
}
