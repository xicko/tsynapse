package nodelink

const (
	CapabilityFolders Capability = "folders"

	MethodFoldersCheck  = "folders.check"
	MethodFoldersLook   = "folders.look"
	MethodFoldersWanted = "folders.wanted"
	MethodFoldersReport = "folders.report"
)

type FolderCheck struct {
	Name string `json:"name"`
	Path string `json:"path,omitempty"`
}

type FolderPlace struct {
	Path    string `json:"path"`
	Files   int    `json:"files"`
	Bytes   int64  `json:"bytes"`
	More    bool   `json:"more,omitempty"`
	Refusal string `json:"refusal,omitempty"`
}

type FoldersWanted struct {
	Folders []WantedFolder `json:"folders"`
}

type WantedFolder struct {
	ID           string       `json:"id"`
	Name         string       `json:"name"`
	Path         string       `json:"path"`
	MayHoldFiles bool         `json:"mayHoldFiles,omitempty"`
	Peers        []FolderPeer `json:"peers"`
}

type FolderPeer struct {
	Name     string `json:"name"`
	EngineID string `json:"engineId"`
	Address  string `json:"address,omitempty"`
}

type FoldersReport struct {
	EngineID string         `json:"engineId,omitempty"`
	Port     int            `json:"port,omitempty"`
	Problem  string         `json:"problem,omitempty"`
	Folders  []FolderReport `json:"folders,omitempty"`
}

type FolderReport struct {
	ID      string `json:"id"`
	Problem string `json:"problem,omitempty"`
}
