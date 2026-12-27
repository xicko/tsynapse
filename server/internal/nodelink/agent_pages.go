package nodelink

const (
	MethodAgentPage = "agent.page"
	MethodAgentFile = "agent.file"

	MethodAgentFileNotSent = "agent.fileNotSent"

	ShowPage    = "show_page"
	ShowPicture = "show_picture"

	PageLimit    = 4 << 20
	PictureLimit = 10 << 20
)

type AgentPageWanted struct {
	Directory string `json:"directory"`
	Address   string `json:"address"`
	Known     string `json:"known,omitempty"`

	SessionID string `json:"sessionId,omitempty"`
	Path      string `json:"path,omitempty"`
	Seal      string `json:"seal,omitempty"`
}

type AgentPageFound struct {
	AttachmentID string `json:"attachmentId,omitempty"`
	Unchanged    bool   `json:"unchanged,omitempty"`
	Path         string `json:"path,omitempty"`
}

type AgentFileWanted struct {
	Directory string `json:"directory"`
	Path      string `json:"path"`

	KnownBytes  int64    `json:"knownBytes,omitempty"`
	KnownSha256 []string `json:"knownSha256,omitempty"`
}

type AgentFileGiven struct {
	Name        string `json:"name"`
	SizeBytes   int64  `json:"sizeBytes"`
	KnownSha256 string `json:"knownSha256,omitempty"`
}

type AgentPageShown struct {
	Title        string `json:"title,omitempty"`
	AttachmentID string `json:"attachmentId"`
	Path         string `json:"path,omitempty"`
}

type AgentNamedFile struct {
	Address string `json:"address"`
	Path    string `json:"path"`
	Title   string `json:"title,omitempty"`
	Sha256  string `json:"sha256"`
	Seal    string `json:"seal"`
}

type AgentPictureShown struct {
	Text         string `json:"text"`
	AttachmentID string `json:"attachmentId"`
}
