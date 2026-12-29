package nodelink

import (
	"time"

	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	MethodAgentStopLoops = "agent.stopLoops"

	MostAgentLoops = 50
	LoopClipMark   = "… [+"

	ShortestLoopPause = time.Minute
	LongestLoopPause  = 30 * 24 * time.Hour

	stoppedPromptBytes = 1000
)

type AgentLoops struct {
	Items []AgentLoop `json:"items"`
}

type AgentStopLoops struct {
	SessionID string      `json:"sessionId"`
	Run       int64       `json:"run"`
	Items     []AgentLoop `json:"items"`
}

type AgentLoop struct {
	ID           string    `json:"id"`
	Prompt       string    `json:"prompt"`
	Schedule     string    `json:"schedule,omitempty"`
	EverySeconds int64     `json:"everySeconds,omitempty"`
	PacesItself  bool      `json:"pacesItself,omitempty"`
	NextAt       time.Time `json:"nextAt"`
	Runs         bool      `json:"runs,omitempty"`
	Stopped      bool      `json:"stopped,omitempty"`
}

func (l AgentLoop) Clipped() AgentLoop {
	if len(l.Prompt) > stoppedPromptBytes {
		l.Prompt = shorten.Bytes(l.Prompt, stoppedPromptBytes) + LoopClipMark
	}
	return l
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
