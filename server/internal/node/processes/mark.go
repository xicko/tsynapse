package processes

import (
	"os"
	"time"
)

const markVariable = "AGENT_SESSION_ID"

type Use struct {
	Processor time.Duration
	Memory    int64
	Processes int
}

type Member struct {
	ID      int
	Started int64
}

func Mark(name string) string {
	return markVariable + "=" + name
}

func OwnMark() string { return os.Getenv(markVariable) }
