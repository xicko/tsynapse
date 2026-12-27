package tmux

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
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
	found, err := here(ctx)
	return found, err == nil
}

func IsStillHere(ctx context.Context) bool {
	_, err := here(ctx)
	return !errors.Is(err, ErrNotRunning)
}

func here(ctx context.Context) (Spot, error) {
	socket, _, _ := strings.Cut(os.Getenv("TMUX"), ",")
	pane := os.Getenv("TMUX_PANE")
	if socket == "" || !paneName.MatchString(pane) {
		return Spot{}, ErrNotRunning
	}
	around := Server{find: findProgram, where: func() []string { return []string{"-S", socket} }}
	marks := newMarks()
	output, err := around.run(ctx, "display-message", "-p", "-t", pane, marks.format("here", hereFields))
	if err != nil {
		return Spot{}, err
	}
	for _, found := range marks.records(output, "here", hereFields) {
		if found["pid"] != "" && found["window_id"] != "" {
			return Spot{SessionID: sessionID(found), WindowID: strings.TrimPrefix(found["window_id"], windowMark), Title: found["pane_title"]}, nil
		}
	}
	return Spot{}, ErrNotRunning
}

func OnlyWindow(ctx context.Context, agent, folder string) (Spot, bool) {
	return OfTheOwner().onlyWindow(ctx, agent, folder)
}

func HasAgent(ctx context.Context, place Spot, agent string) bool {
	return OfTheOwner().hasAgent(ctx, place, agent)
}

func (s Server) hasAgent(ctx context.Context, place Spot, agent string) bool {
	sessions, err := s.List(ctx)
	if err != nil {
		return !errors.Is(err, ErrNotRunning)
	}
	return slices.ContainsFunc(panesWith(sessions, agent), func(found agentPane) bool {
		return found.SessionID == place.SessionID && found.WindowID == place.WindowID
	})
}

func (s Server) onlyWindow(ctx context.Context, agent, folder string) (Spot, bool) {
	sessions, err := s.List(ctx)
	if err != nil || folder == "" {
		return Spot{}, false
	}
	found := slices.DeleteFunc(panesWith(sessions, agent), func(one agentPane) bool { return !isSameFolder(one.folder, folder) })
	if len(found) != 1 {
		return Spot{}, false
	}
	return found[0].Spot, true
}

type agentPane struct {
	Spot

	folder string
}

func panesWith(sessions []Session, agent string) (found []agentPane) {
	for _, known := range sessions {
		for _, window := range known.Windows {
			for _, pane := range window.Panes {
				if pane.Agent == agent {
					found = append(found, agentPane{Spot: Spot{SessionID: known.ID, WindowID: window.ID, Title: pane.Title}, folder: pane.Directory})
				}
			}
		}
	}
	return found
}

func isSameFolder(one, other string) bool {
	if one == other {
		return true
	}
	led, err := filepath.EvalSymlinks(other)
	return err == nil && led == one
}
