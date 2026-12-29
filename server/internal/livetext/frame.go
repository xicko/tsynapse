package livetext

const (
	Snapshot  = "snapshot"
	Open      = "open"
	Text      = "text"
	Done      = "done"
	Heartbeat = "heartbeat"

	Message  = "message"
	Thinking = "thinking"
	Output   = "output"
	Checking = "checking"

	namedBlocks = 100
	recentEnds  = 32
)

type Block struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
	Tool string `json:"tool,omitempty"`
	At   int64  `json:"at,omitempty"`
	Text string `json:"text"`
}

type Ending struct {
	ID       string `json:"id"`
	Sequence int64  `json:"sequence,omitempty"`
}

type Frame struct {
	Type     string   `json:"type"`
	ID       string   `json:"id,omitempty"`
	Kind     string   `json:"kind,omitempty"`
	Tool     string   `json:"tool,omitempty"`
	At       int64    `json:"at,omitempty"`
	Text     string   `json:"text,omitempty"`
	Sequence int64    `json:"sequence,omitempty"`
	Blocks   []Block  `json:"blocks,omitempty"`
	Ended    []Ending `json:"ended,omitempty"`
}

type allowance struct {
	open  int
	bytes int
}

var allowances = map[string]allowance{
	Message:  {open: 4, bytes: 64 << 10},
	Thinking: {open: 4, bytes: 16 << 10},
	Output:   {open: 8, bytes: 16 << 10},
	Checking: {open: 8, bytes: 1 << 10},
}

func (f Frame) isValid() bool {
	_, known := allowances[f.Kind]
	return known && f.ID != "" && len(f.ID) <= namedBlocks && len(f.Tool) <= 2*namedBlocks && f.At >= 0
}

func (b Block) opening() Frame {
	return Frame{Type: Open, ID: b.ID, Kind: b.Kind, Tool: b.Tool, At: b.At, Text: b.Text}
}
