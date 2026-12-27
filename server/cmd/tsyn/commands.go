package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"

	"tailscale.com/client/local"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/hub"
	"github.com/xicko/tsynapse/server/internal/install"
	"github.com/xicko/tsynapse/server/internal/node/agenthooks"
	"github.com/xicko/tsynapse/server/internal/node/files"
	"github.com/xicko/tsynapse/server/internal/node/find"
	"github.com/xicko/tsynapse/server/internal/node/folders"
	"github.com/xicko/tsynapse/server/internal/node/terminal"
	"github.com/xicko/tsynapse/server/internal/node/throttle/trial"
	"github.com/xicko/tsynapse/server/internal/node/tmux"
)

type command func(ctx context.Context, arguments []string, input io.Reader, output io.Writer) error

var commands = map[string]command{
	"node":      runNode,
	"install":   runInstall,
	"uninstall": runUninstall,
	"migrate":   runMigrate,
	"backup":    runBackup,
	"backups":   runBackups,
	"copies":    runCopies,
	"restore":   runRestore,
	"health":    runHealth,
	"status":    runStatus,
	"find-hub":  runFindHub,
	"send":      runSend,
	"copy":      runCopy,
	"paste":     runPaste,
	"heavy":     runHeavy,
	"tell":      runTell,
	"try-limit": runTryLimit,

	"watch-agents":     runWatchAgents,
	agenthooks.Command: runAgentHook,

	tmux.LauncherCommand: becomeShell,
	trial.LoadCommand:    runTryLimitLoad,
}

var errStrayArgument = errors.New("does not belong here, see --help")

func newOptions(name string, output io.Writer) *flag.FlagSet {
	options := flag.NewFlagSet("tsyn "+name, flag.ContinueOnError)
	options.SetOutput(output)
	return options
}

func parse(options *flag.FlagSet, arguments []string) error {
	if err := options.Parse(arguments); err != nil {
		return err
	}
	if options.NArg() > 0 {
		return fmt.Errorf("%q %w", options.Arg(0), errStrayArgument)
	}
	return nil
}

func runInstall(ctx context.Context, arguments []string, _ io.Reader, output io.Writer) error {
	var chosen install.Options
	options := newOptions("install", output)
	options.StringVar(&chosen.Hub, "hub", "", "the `address` of the hub, such as http://hub.example.ts.net:7420")
	options.StringVar(&chosen.HubDevice, "hub-device", "", "refuse every other device than the one with this `id`")
	options.StringVar(&chosen.Capabilities, "capabilities", "", "what the hub may use here, a `list` of battery, wake, adb, power, terminal, agent, notifications, files and folders (default battery,wake,adb,power for a new installation)")
	options.StringVar(&chosen.AgentRoots, "agent-roots", "", "the `folders` where coding agents may work, separated by commas")
	options.StringVar(&chosen.ReceiveDir, "receive-dir", "", "the `folder` for files that are sent to this computer")
	options.StringVar(&chosen.KeepBackups, "keep-backups", "", "`true` or false: let a phone that belongs to you choose this computer to keep copies of the backups of the hub (default true)")
	options.StringVar(&chosen.StayAwake, "stay-awake", "", "`true` or false: keep this computer awake while an agent works, a terminal is in use or a file arrives (default true)")
	options.StringVar(&chosen.Update, "update", "", "`true` or false: follow the hub to its version when nothing runs here (default true)")
	options.StringVar(&chosen.ReleaseKey, "release-key", "", "the public `keys` that may sign a later update, separated by commas. The script of the hub names them")
	options.StringVar(&chosen.WhenBusy, "when-busy", "", "`how` to go on when an agent, a terminal or a transfer would end: wait until it is done, end it now, or stop without a change (default: ask, and stop with exit code 75 where nobody can be asked)")
	if err := parse(options, arguments); err != nil {
		return err
	}
	computer, err := install.This()
	if err != nil {
		return err
	}
	return computer.Install(ctx, chosen, output)
}

func runUninstall(ctx context.Context, arguments []string, _ io.Reader, output io.Writer) error {
	options := newOptions("uninstall", output)
	whenBusy := options.String("when-busy", "", "`how` to go on when an agent, a terminal or a transfer would end: end it, or stop without a change (default: ask, and stop with exit code 75 where nobody can be asked)")
	if err := parse(options, arguments); err != nil {
		return err
	}
	computer, err := install.This()
	if err != nil {
		return err
	}
	logger := newLogger(slog.LevelWarn, os.Stderr)
	return computer.Uninstall(ctx, *whenBusy, output, install.Remains{
		KeptTerminals:     func() (int, error) { return terminal.CountKept(ctx, configFolder()) },
		EndTerminals:      func() { terminal.EndEverything(ctx, configFolder(), logger) },
		EndFolders:        func() { folders.EndEverything(ctx, configFolder(), logger) },
		ForgetAgents:      forgetAgents,
		DiscardUnfinished: func() error { return files.ForgetEverything(logger) },
	})
}

func becomeShell(_ context.Context, arguments []string, _ io.Reader, _ io.Writer) error {
	return tmux.BecomeShell(arguments)
}

func runMigrate(ctx context.Context, arguments []string, _ io.Reader, output io.Writer) error {
	if err := parse(newOptions("migrate", output), arguments); err != nil {
		return err
	}
	settings, err := config.LoadHub()
	if err != nil {
		return err
	}
	return hub.Migrate(ctx, settings)
}

func runHealth(ctx context.Context, arguments []string, _ io.Reader, output io.Writer) error {
	if err := parse(newOptions("health", output), arguments); err != nil {
		return err
	}
	settings, err := config.LoadHub()
	if err != nil {
		return err
	}
	return hub.CheckReady(ctx, settings)
}

func runStatus(ctx context.Context, arguments []string, _ io.Reader, output io.Writer) error {
	if err := parse(newOptions("status", output), arguments); err != nil {
		return err
	}
	settings, err := config.LoadHub()
	if err != nil {
		return err
	}
	text, err := hub.ReadStatus(ctx, settings)
	if err != nil {
		return err
	}
	_, err = io.WriteString(output, text)
	return err
}

func runFindHub(ctx context.Context, arguments []string, _ io.Reader, output io.Writer) error {
	options := newOptions("find-hub", output)
	plain := options.Bool("plain", false, "print one line for each hub instead: its address and its name")
	if err := parse(options, arguments); err != nil {
		return err
	}
	socket := os.Getenv("TAILSCALE_SOCKET")
	hubs, err := find.New(&local.Client{Socket: socket, UseSocketOnly: socket != ""}).Hubs(ctx)
	if err != nil {
		return err
	}
	return printHubs(output, hubs, *plain)
}

func printHubs(output io.Writer, hubs []find.Hub, plain bool) error {
	if !plain {
		return json.NewEncoder(output).Encode(hubs)
	}
	for _, hub := range hubs {
		if _, err := fmt.Fprintln(output, hub.Address, hub.Name); err != nil {
			return err
		}
	}
	return nil
}

func isTerminal(output io.Writer) bool {
	file, isFile := output.(*os.File)
	if !isFile {
		return false
	}
	information, err := file.Stat()
	return err == nil && information.Mode()&os.ModeCharDevice != 0
}

func say(format string, values ...any) {
	fmt.Fprintf(os.Stderr, "tsyn: "+format+"\n", values...)
}
