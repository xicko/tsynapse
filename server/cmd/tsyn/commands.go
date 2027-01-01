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
	"strings"

	"tailscale.com/client/local"

	"github.com/xicko/tsynapse/server/internal/config"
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
	"owner-key": runOwnerKey,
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
	options.Usage = func() { explainOptions(options, name) }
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
	options.StringVar(&chosen.HubDevice, "hub-device", "", "the `id` of the hub in Tailscale. The node then refuses every other device")
	options.StringVar(&chosen.Capabilities, "capabilities", "", "what the hub may use on this computer, a `list` of "+strings.Join(config.Capabilities(), ", ")+" (default battery,wake,adb,power for a new installation)")
	options.StringVar(&chosen.AgentRoots, "agent-roots", "", "the `folders` where AI agents may work, separated by commas")
	options.StringVar(&chosen.ReceiveDir, "receive-dir", "", "the `folder` for files that are sent to this computer")
	options.StringVar(&chosen.KeepBackups, "keep-backups", "", "`true` or false: let your phone choose this computer to keep copies of the backups of the hub (default true)")
	options.StringVar(&chosen.StayAwake, "stay-awake", "", "`true` or false: keep this computer awake while an agent works, a terminal is in use or a file arrives (default true)")
	options.StringVar(&chosen.Update, "update", "", "`true` or false: update to the version of the hub when nothing runs here (default true)")
	options.StringVar(&chosen.ReleaseKey, "release-key", "", "the public `keys` that may sign a later update, separated by commas. The install command of the hub fills them in")
	options.StringVar(&chosen.WhenBusy, "when-busy", "", "`what` to do when an agent, a terminal or a transfer would end: wait until it is done, end it now, or stop without a change (default: ask, and stop with exit code 75 where nobody can be asked)")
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
	whenBusy := options.String("when-busy", "", "`what` to do when an agent, a terminal or a transfer would end: end it, or stop without a change (default: ask, and stop with exit code 75 where nobody can be asked)")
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

func runFindHub(ctx context.Context, arguments []string, _ io.Reader, output io.Writer) error {
	options := newOptions("find-hub", output)
	plain := options.Bool("plain", false, "print one line for each hub instead: its address and its name")
	if err := parse(options, arguments); err != nil {
		return err
	}
	socket := tailscaleSocket()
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
