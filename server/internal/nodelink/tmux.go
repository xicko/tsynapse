package nodelink

import "time"

type TmuxList struct {
	Sessions []TmuxSession `json:"sessions"`
}

type TmuxSession struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	CreatedAt   time.Time    `json:"createdAt"`
	ActiveAt    time.Time    `json:"activeAt"`
	Attached    int          `json:"attached"`
	TerminalIDs []string     `json:"terminalIds,omitempty"`
	Windows     []TmuxWindow `json:"windows"`
}

type TmuxWindow struct {
	ID       string     `json:"id"`
	Name     string     `json:"name"`
	IsActive bool       `json:"isActive,omitempty"`
	Panes    []TmuxPane `json:"panes"`
}

type TmuxPane struct {
	IsActive  bool   `json:"isActive,omitempty"`
	Running   string `json:"running,omitempty"`
	Directory string `json:"directory,omitempty"`
	Agent     string `json:"agent,omitempty"`
	Title     string `json:"title,omitempty"`
}

type TmuxAttach struct {
	TerminalOpen
	SessionID string `json:"sessionId"`
	WindowID  string `json:"windowId,omitempty"`
	Fits      bool   `json:"fits,omitempty"`
}

type TmuxChange struct {
	TerminalID string `json:"terminalId"`
	WindowID   string `json:"windowId,omitempty"`
	Fits       *bool  `json:"fits,omitempty"`
}

type TmuxEnd struct {
	SessionID string `json:"sessionId"`
}

type TmuxView struct {
	SessionID string `json:"sessionId"`
	Name      string `json:"name"`
	Others    int    `json:"others,omitempty"`
	Fits      bool   `json:"fits,omitempty"`
}

type TerminalWatch struct {
	On *bool `json:"on,omitempty"`
}

type TerminalWatched struct {
	Available  bool `json:"available"`
	On         bool `json:"on"`
	Unreadable bool `json:"unreadable,omitempty"`
	AsksFirst  bool `json:"asksFirst,omitempty"`

	Silent []string `json:"silent,omitempty"`
}
