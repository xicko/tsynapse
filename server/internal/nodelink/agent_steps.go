package nodelink

type AgentChange struct {
	Kind    string `json:"kind"`
	Path    string `json:"path"`
	From    string `json:"from,omitempty"`
	Added   int64  `json:"added"`
	Removed int64  `json:"removed"`
	Diff    string `json:"diff,omitempty"`
	Omitted int64  `json:"omitted,omitempty"`
}
