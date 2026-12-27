package terminal

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/xicko/tsynapse/server/internal/installed"
	"github.com/xicko/tsynapse/server/internal/node/agenthooks"
	"github.com/xicko/tsynapse/server/internal/node/tools"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type agentSettings struct {
	settings agenthooks.Settings
	program  string
}

func ownAgentSettings() (agentSettings, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return agentSettings{}, fmt.Errorf("find the home folder: %w", err)
	}
	program, err := installed.Itself()
	if err != nil {
		return agentSettings{}, err
	}
	return agentSettings{settings: agenthooks.OfClaude(home), program: program}, nil
}

func (e *Executor) watchAgents(ctx context.Context, body json.RawMessage) (any, error) {
	var asked nodelink.TerminalWatch
	if err := json.Unmarshal(body, &asked); err != nil {
		return nil, errNotValid
	}
	if !isInstalled(ctx, agenthooks.Claude) {
		return nodelink.TerminalWatched{}, nil
	}
	own, err := e.agents()
	if err != nil {
		return nil, err
	}
	switch {
	case asked.On == nil:
	case *asked.On:
		err = own.settings.Set(own.program)
	default:
		err = own.settings.Remove()
	}
	if err != nil {
		e.logger.Warn("the settings of an agent stay as they are", "error", err)
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "the settings of Claude Code on this computer cannot be changed. They may hold a mistake")
	}
	return nodelink.TerminalWatched{Available: true, On: own.settings.AreOn(), Unreadable: !own.settings.AreReadable()}, nil
}

func isInstalled(ctx context.Context, name string) bool {
	_, err := tools.Find(ctx, name)
	return err == nil
}

func (e *Executor) repairWatching() {
	if e.agents == nil {
		return
	}
	own, err := e.agents()
	if err == nil {
		err = own.settings.Repair(own.program)
	}
	if err != nil {
		e.logger.Warn("the hooks of an agent were not looked at", "error", err)
	}
}
