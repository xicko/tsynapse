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

Lets Claude Code tell your devices when it waits for you, is done or failed,
also when you started it yourself in a terminal or in tmux. It adds four hooks
to the settings of Claude Code and changes nothing else there. "off" takes them
out again. Without on or off it says whether they are there.

`
)

var errWatch = errors.New("say on or off: tsyn watch-agents on")

func runWatchAgents(_ context.Context, arguments []string, _ io.Reader, output io.Writer) error {
	options := newOptions("watch-agents", os.Stderr)
	options.Usage = func() { _, _ = io.WriteString(os.Stderr, watchDescription) }
	if err := options.Parse(arguments); err != nil {
		return err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("find the home folder: %w", err)
	}
	settings := agenthooks.OfClaude(home)
	switch {
	case options.NArg() == 0:
		return sayWhetherSet(settings, output)
	case slices.Equal(options.Args(), []string{turnOn}):
		return watchAgents(settings, output)
	case slices.Equal(options.Args(), []string{turnOff}):
		if err := settings.Remove(); err != nil {
			return err
		}
		_, err = fmt.Fprintln(output, "Claude Code tells your devices nothing any more.")
		return err
	}
	return errWatch
}

func forgetAgents() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("find the home folder: %w", err)
	}
	return agenthooks.OfClaude(home).Remove()
}

func sayWhetherSet(settings agenthooks.Settings, output io.Writer) error {
	program, err := installed.Itself()
	if err != nil {
		return err
	}
	isSet, err := settings.AreSet(program)
	if err != nil {
		return err
	}
	words := "Claude Code tells your devices nothing yet. \"tsyn watch-agents on\" changes that."
	if isSet {
		words = "Claude Code tells your devices when it waits for you, is done or failed."
	}
	_, err = fmt.Fprintln(output, words)
	return err
}

func watchAgents(settings agenthooks.Settings, output io.Writer) error {
	if _, err := sendSettings(""); err != nil {
		return err
	}
	program, err := installed.Itself()
	if err != nil {
		return err
	}
	if err := settings.Set(program); err != nil {
		return err
	}
	_, err = fmt.Fprintf(output, "Claude Code tells your devices when it waits for you, is done or failed. The hooks are in %s\n", settings.Path)
	return err
}

func runAgentHook(ctx context.Context, arguments []string, input io.Reader, _ io.Writer) error {
	if processes.OwnMark() != "" || !slices.Equal(arguments, []string{agenthooks.Claude}) {
		return nil
	}
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGHUP)
	defer stop()
	if err := passOn(ctx, input); err != nil {
		say("%v", err)
	}
	return nil
}

func passOn(ctx context.Context, input io.Reader) error {
	told, err := agenthooks.Read(input)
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
