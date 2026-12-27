package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"slices"
	"syscall"

	"github.com/xicko/tsynapse/server/internal/installed"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/agenthooks"
	"github.com/xicko/tsynapse/server/internal/node/processes"
)

const (
	turnOn  = "on"
	turnOff = "off"

	watchDescription = `Usage: tsyn watch-agents on|off

Lets Claude Code and Codex tell your devices when they wait for you or are
done, also when you started them yourself in a terminal or in tmux. It adds
hooks to their settings and changes nothing else there. "off" takes them out
again. Without on or off it says whether they are there.

`
	tellNothing = "Your agents in terminals tell your devices nothing."
	tellAll     = "Your agents in terminals tell your devices when they wait for you or are done."
	codexAsks   = "Codex asks about it at its next start. Choose there to trust the hooks."
)

var (
	errWatch   = errors.New("say on or off: tsyn watch-agents on")
	errNoAgent = errors.New("neither Claude Code nor Codex is installed here")
)

func runWatchAgents(ctx context.Context, arguments []string, _ io.Reader, output io.Writer) error {
	options := newOptions("watch-agents", os.Stderr)
	options.Usage = func() { _, _ = io.WriteString(os.Stderr, watchDescription) }
	if err := options.Parse(arguments); err != nil {
		return err
	}
	agents, err := agenthooks.Here(ctx)
	if err != nil {
		return err
	}
	switch {
	case options.NArg() == 0:
	case slices.Equal(options.Args(), []string{turnOn}):
		err = watchAgents(agents)
	case slices.Equal(options.Args(), []string{turnOff}):
		err = forgetAgents()
	default:
		err = errWatch
	}
	if err != nil {
		return err
	}
	return sayWatch(agents.Look(), output)
}

func sayWatch(seen agenthooks.Watch, output io.Writer) error {
	words := tellNothing
	if seen.On {
		words = tellAll
	}
	if seen.AsksFirst {
		words += "\n" + codexAsks
	}
	_, err := fmt.Fprintln(output, words)
	return err
}

func watchAgents(agents agenthooks.Agents) error {
	if !agents.Look().Available {
		return errNoAgent
	}
	if _, err := sendSettings(""); err != nil {
		return err
	}
	program, err := installed.Itself()
	if err != nil {
		return err
	}
	return agents.Set(program)
}

func forgetAgents() error {
	agents, err := agenthooks.Everywhere()
	if err != nil {
		return err
	}
	return agents.Remove()
}

func runAgentHook(ctx context.Context, arguments []string, input io.Reader, _ io.Writer) error {
	if processes.OwnMark() != "" || len(arguments) != 1 || !slices.Contains(agenthooks.Names(), arguments[0]) {
		return nil
	}
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGHUP)
	defer stop()
	if err := passOn(ctx, arguments[0], input); err != nil {
		say("%v", err)
	}
	return nil
}

func passOn(ctx context.Context, program string, input io.Reader) error {
	told, err := agenthooks.Read(program, input)
	if err != nil {
		return err
	}
	settings, err := sendSettings("")
	if err != nil {
		return err
	}
	hub, err := node.NewHubRequests(settings)
	if err != nil {
		return err
	}
	return agenthooks.NewTeller(hub, configFolder()).Tell(ctx, told)
}
