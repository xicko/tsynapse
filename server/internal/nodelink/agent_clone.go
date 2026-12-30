package nodelink

import "time"

const (
	MethodAgentClone = "agent.clone"
	AgentOffersClone = "clone"

	LongestClone = 2 * time.Hour
)

type AgentClone struct {
	Address string `json:"address"`
	Folder  string `json:"folder"`
}
