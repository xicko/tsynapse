package tmux

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

type Place struct {
	Window string
	Folder string
}

func (s Server) Open(ctx context.Context, name string, places []Place) error {
	if len(places) == 0 {
		return errors.New("a session needs a window")
	}
	var arguments []string
	for number, place := range places {
		command := []string{"new-window", "-d", "-t", exactly(name)}
		if number == 0 {
			command = []string{"new-session", "-d", "-s", asWritten(name)}
		} else {
			arguments = append(arguments, ";")
		}
		if place.Window != "" {
			command = append(command, "-n", asWritten(place.Window))
		}
		if place.Folder != "" {
			command = append(command, "-c", asWritten(place.Folder))
		}
		arguments = append(arguments, literal(command)...)
	}
	program, err := s.find(ctx)
	if err != nil {
		return fmt.Errorf("find tmux: %w", err)
	}
	all := append([]string{"tmux", "-u"}, s.where()...)
	if _, err := ask(ctx, program, append(all, arguments...)); err != nil {
		return fmt.Errorf("open a session: %w", err)
	}
	return nil
}

func asWritten(text string) string { return strings.ReplaceAll(text, "#", "##") }
