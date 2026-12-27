package comeback

import (
	"context"
	"errors"

	"github.com/xicko/tsynapse/server/internal/node/processes"
	"github.com/xicko/tsynapse/server/internal/node/tmux"
)

const (
	firstFleetingPort = 32768
	mostWindows       = 20
)

func portsOf(holders *processes.Holders) Lister {
	return func(ctx context.Context) ([]Thing, error) {
		held, err := holders.Below(ctx, firstFleetingPort)
		if err != nil {
			return nil, err
		}
		var found []Thing
		for _, one := range held {
			found = append(found, Thing{Kind: Port, Name: one.Program, Port: one.Port})
		}
		return found, nil
	}
}

func sessions(ctx context.Context) ([]Thing, error) {
	return sessionsOf(ctx, tmux.OfTheOwner())
}

func sessionsOf(ctx context.Context, server tmux.Server) ([]Thing, error) {
	listed, err := server.List(ctx)
	if errors.Is(err, tmux.ErrNotRunning) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var found []Thing
	for _, session := range listed {
		one := Thing{Kind: Tmux, Name: session.Name}
		for _, window := range session.Windows[:min(len(session.Windows), mostWindows)] {
			shown := Window{Name: window.Name}
			for _, pane := range window.Panes {
				if pane.IsActive || shown.Folder == "" {
					shown.Folder = pane.Directory
				}
			}
			one.Windows = append(one.Windows, shown)
		}
		found = append(found, one)
	}
	return found, nil
}
