package nodelink

const (
	MethodAgentPush = "agent.push"

	PushNoRemote     = "no_remote"
	PushOtherAddress = "other_address"
	PushAllSent      = "all_sent"
	PushSignedOut    = "signed_out"
	PushLoginWaits   = "login_waits"
	PushUnknownHost  = "unknown_host"
	PushUnreachable  = "unreachable"
	PushRefused      = "refused"

	OmittedLarge      = "large"
	OmittedSecret     = "secret"
	OmittedFilter     = "filter"
	OmittedRepository = "repository"
)

type AgentPushAsk struct {
	Folder string `json:"folder"`
	Branch string `json:"branch,omitempty"`
	Seen   string `json:"seen,omitempty"`
}

type AgentPush struct {
	Obstacle     string        `json:"obstacle,omitempty"`
	Reason       string        `json:"reason,omitempty"`
	Pushed       bool          `json:"pushed,omitempty"`
	Address      string        `json:"address,omitempty"`
	Branch       string        `json:"branch,omitempty"`
	Commits      int64         `json:"commits,omitempty"`
	Files        []string      `json:"files,omitempty"`
	FileCount    int64         `json:"fileCount,omitempty"`
	Omitted      []PushOmitted `json:"omitted,omitempty"`
	OmittedCount int64         `json:"omittedCount,omitempty"`
	Seal         string        `json:"seal,omitempty"`
}

type PushOmitted struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}
