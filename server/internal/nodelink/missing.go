package nodelink

import "time"

const (
	MethodNotBack     = "node.notBack"
	MethodNotBackList = "terminal.notBack"
	MethodStartAgain  = "terminal.startAgain"
	MethodLeaveOff    = "terminal.leaveOff"

	MostNotBack    = 100
	LongestNotBack = 300
)

type NotBack struct {
	Count int       `json:"count"`
	Since time.Time `json:"since,omitzero"`
}

type NotBackList struct {
	Since time.Time      `json:"since,omitzero"`
	Items []NotBackThing `json:"items"`
}

type NotBackThing struct {
	ID       string   `json:"id"`
	Kind     string   `json:"kind"`
	Name     string   `json:"name"`
	Port     uint16   `json:"port,omitempty"`
	Windows  []string `json:"windows,omitempty"`
	CanStart bool     `json:"canStart,omitempty"`
}

type NotBackChoice struct {
	ID string `json:"id"`
}
