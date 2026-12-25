package nodelink

import "time"

type AgentFolder struct {
	Path      string    `json:"path"`
	ChangedAt time.Time `json:"changedAt"`
}

type AgentFolders struct {
	Roots    []string      `json:"roots"`
	Folders  []AgentFolder `json:"folders"`
	Complete bool          `json:"complete"`
}
