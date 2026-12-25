package nodelink

const (
	MethodAgentLimit       = "agent.limit"
	MethodAgentLimitWanted = "agent.limitWanted"
)

type AgentLimitChoice struct {
	Percent *int `json:"percent,omitempty"`
}

type AgentLimitState struct {
	Percent     int    `json:"percent"`
	Automatic   bool   `json:"automatic,omitempty"`
	InUse       bool   `json:"inUse,omitempty"`
	Approximate bool   `json:"approximate,omitempty"`
	Problem     string `json:"problem,omitempty"`
}
