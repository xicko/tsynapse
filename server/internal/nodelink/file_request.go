package nodelink

const (
	MethodFileRequest = "terminal.sendFile"
	MethodFileNotSent = "terminal.fileNotSent"
)

type FileRequest struct {
	Key          string `json:"key"`
	Path         string `json:"path"`
	RecipientID  string `json:"recipientId,omitempty"`
	KeepSeconds  int64  `json:"keepSeconds,omitempty"`
	LargestBytes int64  `json:"largestBytes"`
	OnlyHarmless bool   `json:"onlyHarmless,omitempty"`
}

type FilePromised struct {
	Name      string `json:"name"`
	SizeBytes int64  `json:"sizeBytes"`
	TooLarge  bool   `json:"tooLarge,omitempty"`
	IsPrivate bool   `json:"isPrivate,omitempty"`
}

type FileNotSent struct {
	Name        string `json:"name"`
	RecipientID string `json:"recipientId,omitempty"`
	Reason      string `json:"reason"`
}
