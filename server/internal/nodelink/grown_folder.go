package nodelink

import "time"

const (
	MethodGrownFolder = "terminal.grownFolder"

	LongestFolder = 1_000
)

type GrownFolder struct {
	Folder string    `json:"folder,omitempty"`
	Bytes  int64     `json:"bytes,omitempty"`
	Since  time.Time `json:"since,omitzero"`
}
