package deliveries

import "github.com/xicko/tsynapse/server/internal/nodelink"

type said struct {
	Begin  *wish   `json:"begin"`
	Fetch  *order  `json:"fetch"`
	Forget *forget `json:"forget"`
	Stop   string  `json:"stop"`
}

type order struct {
	ID        string              `json:"id"`
	Request   string              `json:"request"`
	FileID    string              `json:"fileId"`
	Name      string              `json:"name"`
	SizeBytes int64               `json:"sizeBytes"`
	SHA256    string              `json:"sha256"`
	Folder    string              `json:"folder"`
	Group     *nodelink.FileGroup `json:"group"`
}

type forget struct {
	ID      string `json:"id"`
	Request string `json:"request"`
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
	Fetched string `json:"fetched,omitempty"`
	Problem string `json:"problem,omitempty"`
}

type endLine struct {
	ID    string `json:"id"`
	Ended ending `json:"ended"`
}
