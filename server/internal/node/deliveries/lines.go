package deliveries

type said struct {
	Begin *wish  `json:"begin"`
	Stop  string `json:"stop"`
}

type wish struct {
	ID          string `json:"id"`
	Request     string `json:"request"`
	Path        string `json:"path"`
	Name        string `json:"name"`
	RecipientID string `json:"recipientId"`
	KeepSeconds int64  `json:"keepSeconds"`
	Folder      string `json:"folder"`
	Group       *group `json:"group"`
}

type group struct {
	Key   string `json:"key"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type step string

const (
	reading  step = "reading"
	straight step = "direct"
	through  step = "hub"
)

type progress struct {
	Step      step   `json:"step"`
	DoneBytes int64  `json:"doneBytes"`
	UploadID  string `json:"uploadId,omitempty"`
}

type progressLine struct {
	ID       string   `json:"id"`
	Progress progress `json:"progress"`
}

type ending struct {
	Way     string `json:"way,omitempty"`
	Problem string `json:"problem,omitempty"`
}

type endLine struct {
	ID    string `json:"id"`
	Ended ending `json:"ended"`
}
