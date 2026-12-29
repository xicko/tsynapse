package nodelink

import "time"

const (
	MethodAgentNotes      = "agent.notes"
	MethodAgentNote       = "agent.note"
	MethodAgentDeleteNote = "agent.deleteNote"
)

const (
	MostNotes        = 500
	LongestNoteName  = 255
	LongestNoteTitle = 200
	LongestNoteAbout = 500
)

type AgentNotesWanted struct {
	Directory string `json:"directory"`
}

type AgentNotes struct {
	Notes    []AgentNote `json:"notes"`
	Complete bool        `json:"complete"`
}

type AgentNote struct {
	Name      string    `json:"name"`
	Title     string    `json:"title"`
	About     string    `json:"about,omitempty"`
	ChangedAt time.Time `json:"changedAt"`
}

type AgentNoteWanted struct {
	Directory string `json:"directory"`
	Name      string `json:"name"`
}

type AgentNoteRead struct {
	Text    string `json:"text"`
	Version string `json:"version"`
}

type AgentNoteDelete struct {
	Directory string `json:"directory"`
	Name      string `json:"name"`
	Version   string `json:"version"`
}

type AgentNoteDeleted struct {
	Deleted bool `json:"deleted"`
}
