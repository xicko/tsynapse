package tmux

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	sessionMark = "$"
	windowMark  = "@"
	ignoreSize  = "ignore-size"
)

var firstNumbers = regexp.MustCompile(`^(?:next-)?(\d+)\.(\d+)`)

func (s Session) number() string {
	return s.ID[strings.LastIndexByte(s.ID, '-')+1:]
}

func (s Session) HasWindow(id string) bool {
	return slices.ContainsFunc(s.Windows, func(window Window) bool { return window.ID == id })
}

func (s Session) CanSpareSize() bool {
	parts := firstNumbers.FindStringSubmatch(s.version)
	if parts == nil {
		return true
	}
	major, _ := strconv.Atoi(parts[1])
	minor, _ := strconv.Atoi(parts[2])
	return major > 3 || major == 3 && minor >= 2
}

func (s Server) Attach(ctx context.Context, to Session, windowID string, sparesSize bool) (program string, arguments []string, err error) {
	asked := []string{"attach-session", "-E"}
	if sparesSize {
		asked = append(asked, "-f", ignoreSize)
	}
	return s.command(ctx, append(asked, "-t", to.target(windowID))...)
}

func (s Session) target(windowID string) string {
	target := sessionMark + s.number() + ":"
	if windowID != "" {
		target += windowMark + windowID
	}
	return target
}

func (s Server) Show(ctx context.Context, in Session, windowID string) error {
	if _, err := s.run(ctx, "select-window", "-t", in.target(windowID)); err != nil {
		return fmt.Errorf("show a window: %w", err)
	}
	return nil
}

func (s Server) SpareSize(ctx context.Context, client Client, spares bool) error {
	if client.ignoresSize == spares {
		return nil
	}
	flag := ignoreSize
	if !spares {
		flag = "!" + ignoreSize
	}
	if _, err := s.run(ctx, "refresh-client", "-t", client.name, "-f", flag); err != nil {
		return fmt.Errorf("change whose size counts: %w", err)
	}
	tellSize(client.Process)
	return nil
}

func (c Client) SparesSize() bool {
	return c.ignoresSize
}

func (s Server) End(ctx context.Context, id string) error {
	ending, err := s.Find(ctx, id)
	if err != nil {
		return err
	}
	if _, err := s.run(ctx, "kill-session", "-t", ending.target("")); err != nil {
		return fmt.Errorf("end a session: %w", err)
	}
	return nil
}
