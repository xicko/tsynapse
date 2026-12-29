package nodelink

const (
	MethodAgentMakeFolder = "agent.makeFolder"
	AgentOffersNewFolder  = "new_folder"
)

type AgentNewFolder struct {
	Folder     string `json:"folder"`
	Repository bool   `json:"repository,omitempty"`
}

type AgentFolderMade struct {
	Folder string `json:"folder"`
}
