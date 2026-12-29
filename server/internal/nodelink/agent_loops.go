package nodelink

import "time"

const MostAgentLoops = 50

type AgentLoops struct {
	Items []AgentLoop `json:"items"`
}

type AgentLoop struct {
	ID           string    `json:"id"`
	Prompt       string    `json:"prompt"`
	Schedule     string    `json:"schedule,omitempty"`
	EverySeconds int64     `json:"everySeconds,omitempty"`
	PacesItself  bool      `json:"pacesItself,omitempty"`
	NextAt       time.Time `json:"nextAt"`
}

func (l AgentLoop) Repeats() bool {
	return l.EverySeconds > 0
}

func (l AgentLoop) After(now time.Time) AgentLoop {
	every := time.Duration(l.EverySeconds) * time.Second
	if passed := now.Sub(l.NextAt); every > 0 && passed >= 0 {
		l.NextAt = l.NextAt.Add((passed/every + 1) * every)
	}
	return l
}
