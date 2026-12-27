package terminal

import (
	"context"
	"encoding/json"

	"github.com/xicko/tsynapse/server/internal/installed"
	"github.com/xicko/tsynapse/server/internal/node/agenthooks"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (e *Executor) watchAgents(ctx context.Context, body json.RawMessage) (any, error) {
	var asked nodelink.TerminalWatch
	if err := json.Unmarshal(body, &asked); err != nil {
		return nil, errNotValid
	}
	agents, err := e.agents(ctx)
	if err != nil {
		return nil, err
	}
	if asked.On != nil {
		if err := changeWatch(agents, *asked.On); err != nil {
			e.logger.Warn("the settings of an agent stay as they are", "error", err)
			return nil, nodelink.Errorf(nodelink.CodeUnavailable, "the settings of an agent on this computer cannot be changed. They may hold a mistake")
		}
	}
	seen := agents.Look()
	return nodelink.TerminalWatched{Available: seen.Available, On: seen.On, Unreadable: seen.Unreadable, AsksFirst: seen.AsksFirst, Silent: seen.Silent}, nil
}

func changeWatch(agents agenthooks.Agents, on bool) error {
	if !on {
		return agents.Remove()
	}
	program, err := installed.Itself()
	if err != nil {
		return err
	}
	return agents.Set(program)
}

func (e *Executor) repairWatching(ctx context.Context) {
	if e.agents == nil {
		return
	}
	agents, err := e.agents(ctx)
	if err == nil {
		err = repairWatch(agents)
	}
	if err != nil {
		e.logger.Warn("the hooks of an agent were not looked at", "error", err)
	}
}

func repairWatch(agents agenthooks.Agents) error {
	program, err := installed.Itself()
	if err != nil {
		return err
	}
	return agents.Repair(program)
}
