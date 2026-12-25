package nodelink

const MethodAgentPlaces = "agent.places"

const MostAgentPlaces = 100

const (
	PlaceRepository = "repository"
	PlaceFolder     = "folder"
	PlaceSeveral    = "several"
	PlaceGone       = "gone"
)

type AgentPlacesAsk struct {
	Folders []string `json:"folders"`
}

type AgentPlaces struct {
	Places []AgentPlace `json:"places"`
}

type AgentPlace struct {
	Folder string `json:"folder"`
	Kind   string `json:"kind"`
	Main   string `json:"main,omitempty"`
	Remote string `json:"remote,omitempty"`
	Apart  bool   `json:"apart,omitempty"`
}
