package nodelink

const MethodAgentSkills = "agent.skills"

const (
	SkillsWithoutCodex    = "no_codex"
	SkillsNeedNewerCodex  = "old_codex"
	SkillsCannotBeRead    = "unreadable"
	MostSkillsTurnedOff   = 1000
	LongestSkillID        = 128
	LongestSkillAbout     = 1024
	LongestSkillShownName = 200
)

type AgentSkillsWanted struct {
	Off []string `json:"off,omitempty"`
}

type AgentSkill struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	About     string `json:"about,omitempty"`
	Bytes     int64  `json:"bytes"`
	IsPartial bool   `json:"partial,omitempty"`
	Scripts   bool   `json:"scripts,omitempty"`
	Hooks     bool   `json:"hooks,omitempty"`
	On        bool   `json:"on,omitempty"`
	LeftOut   string `json:"leftOut,omitempty"`
	Tokens    int64  `json:"tokens"`
}

type AgentSkills struct {
	Obstacle string       `json:"obstacle,omitempty"`
	Skills   []AgentSkill `json:"skills"`
	Complete bool         `json:"complete"`
}
