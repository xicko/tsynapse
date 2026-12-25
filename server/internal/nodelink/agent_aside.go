package nodelink

const MethodAgentAside = "agent.aside"

const LongestAside = 64 << 10

type AgentAside struct {
	Provider     string `json:"provider"`
	Instructions string `json:"instructions"`
	Text         string `json:"text"`
}

type AgentAsideAnswer struct {
	Text string `json:"text"`
}
