package nodelink

const (
	MethodAgentInstructions     = "agent.instructions"
	MethodAgentSaveInstructions = "agent.saveInstructions"
)

const (
	InstructionsForClaude = "CLAUDE.md"
	InstructionsForAll    = "AGENTS.md"

	InstructionsElsewhere  = "elsewhere"
	InstructionsLarge      = "large"
	InstructionsUnreadable = "unreadable"

	InstructionsLimit = 128 << 10
)

type AgentInstructionsWanted struct {
	Directory string `json:"directory,omitempty"`
}

type AgentInstructions struct {
	Files []AgentInstructionFile `json:"files"`
}

type AgentInstructionFile struct {
	Name     string `json:"name"`
	Personal bool   `json:"personal,omitempty"`
	Path     string `json:"path"`
	Text     string `json:"text,omitempty"`
	Version  string `json:"version,omitempty"`
	Obstacle string `json:"obstacle,omitempty"`
}

type AgentInstructionsChange struct {
	Directory string `json:"directory,omitempty"`
	Name      string `json:"name"`
	Version   string `json:"version,omitempty"`
	Text      string `json:"text"`
}

type AgentInstructionsSaved struct {
	Saved bool `json:"saved"`
}
