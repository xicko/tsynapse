package tmux

import (
	"context"
	"os"
	"regexp"
	"strings"
)

var (
	paneName   = regexp.MustCompile(`^%[0-9]{1,20}$`)
	hereFields = []string{"pid", "start_time", "session_id", "window_id", "pane_title"}
)

type Spot struct {
	SessionID string
	WindowID  string
	Title     string
}

func Here(ctx context.Context) (Spot, bool) {
	socket, _, _ := strings.Cut(os.Getenv("TMUX"), ",")
	pane := os.Getenv("TMUX_PANE")
	if socket == "" || !paneName.MatchString(pane) {
		return Spot{}, false
	}
	around := Server{find: findProgram, where: func() []string { return []string{"-S", socket} }}
	marks := newMarks()
	output, err := around.run(ctx, "display-message", "-p", "-t", pane, marks.format("here", hereFields))
	if err != nil {
		return Spot{}, false
	}
	for _, found := range marks.records(output, "here", hereFields) {
		return Spot{SessionID: sessionID(found), WindowID: strings.TrimPrefix(found["window_id"], windowMark), Title: found["pane_title"]}, true
	}
	return Spot{}, false
}
