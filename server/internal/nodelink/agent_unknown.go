package nodelink

type AgentUnknown struct {
	Version string             `json:"version,omitempty"`
	Kinds   []AgentUnknownKind `json:"kinds"`
}

type AgentUnknownKind struct {
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

type AgentKnown struct {
	Provider string   `json:"provider"`
	Kinds    []string `json:"kinds"`
	Settled  []string `json:"settled,omitempty"`
}
