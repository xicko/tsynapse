package nodelink

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	MethodTerminalRun = "terminal.run"

	LongestCommand        = 10 * time.Minute
	LongestWatchedCommand = 6 * time.Hour
	CommandOutputEnd      = 64 << 10
)

var plainArgument = regexp.MustCompile(`^[\p{L}\p{N}_@%+=:,./~^-]+$`)

type TerminalRun struct {
	Folder  string   `json:"folder,omitempty"`
	Command []string `json:"command"`
	Seconds int      `json:"seconds,omitempty"`
	OnlyTry bool     `json:"onlyTry,omitempty"`
	Watched bool     `json:"watched,omitempty"`
}

type TerminalPart struct {
	Text    string `json:"text"`
	LeftOut int64  `json:"leftOut,omitempty"`
}

type TerminalRan struct {
	Folder       string `json:"folder"`
	ExitCode     int    `json:"exitCode"`
	Output       string `json:"output,omitempty"`
	LeftOut      int64  `json:"leftOut,omitempty"`
	TimedOut     bool   `json:"timedOut,omitempty"`
	Milliseconds int64  `json:"milliseconds,omitempty"`
}

func CommandLine(arguments []string) string {
	written := make([]string, 0, len(arguments))
	for _, argument := range arguments {
		if !plainArgument.MatchString(argument) {
			argument = strconv.Quote(argument)
		}
		written = append(written, argument)
	}
	return strings.Join(written, " ")
}
