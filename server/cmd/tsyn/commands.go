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
	"time"

	"tailscale.com/client/local"

	"github.com/xicko/tsynapse/server/internal/backup"
	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/hub"
	"github.com/xicko/tsynapse/server/internal/install"
	"github.com/xicko/tsynapse/server/internal/node/files"
	"github.com/xicko/tsynapse/server/internal/node/find"
	"github.com/xicko/tsynapse/server/internal/version"
)

type command func(ctx context.Context, arguments []string, input io.Reader, output io.Writer) error

var commands = map[string]command{
	"node":         runNode,
	"install":      runInstall,
	"uninstall":    runUninstall,
	"migrate":      runMigrate,
	"backup":       runBackup,
	"restore":      runRestore,
	"import-tsync": runImport,
	"health":       runHealth,
	"find-hub":     runFindHub,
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
	options.StringVar(&chosen.Capabilities, "capabilities", "", "what the hub may use here, a `list` of battery, wake, adb, terminal, agent, notifications and files (default battery,wake,adb)")
	options.StringVar(&chosen.AgentRoots, "agent-roots", "", "the `folders` where coding agents may work, separated by commas")
	options.StringVar(&chosen.ReceiveDir, "receive-dir", "", "the `folder` for files that are sent to this computer")
	options.StringVar(&chosen.StayAwake, "stay-awake", "", "`true` or false: keep this computer awake while an agent works, a terminal is in use or a file arrives (default true)")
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
	if err := parse(newOptions("uninstall", output), arguments); err != nil {
		return err
	}
	computer, err := install.This()
	if err != nil {
		return err
	}
	return computer.Uninstall(ctx, output, func() error {
		return files.ForgetEverything(newLogger(slog.LevelWarn, os.Stderr))
	})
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

func runBackup(ctx context.Context, arguments []string, _ io.Reader, output io.Writer) error {
	if err := parse(newOptions("backup", os.Stderr), arguments); err != nil {
		return err
	}
	if file, isFile := output.(*os.File); isFile && isTerminal(file) {
		return errors.New("a backup is not text. Send it to a file: tsyn backup > tsynapse.tar")
	}
	settings, err := config.LoadHub()
	if err != nil {
		return err
	}
	saved, err := backup.Save(ctx, placeOf(settings), output, version.Current(), time.Now())
	if err != nil {
		return err
	}
	for _, id := range saved.Lost {
		tell("the content of the file %s is missing on disk, so the backup does not have it", id)
	}
	tell("saved %d rows and %d files", saved.Rows, saved.Files)
	return nil
}

func runRestore(ctx context.Context, arguments []string, input io.Reader, _ io.Writer) error {
	options := newOptions("restore", os.Stderr)
	replace := options.Bool("replace", false, "delete what the hub holds now")
	if err := parse(options, arguments); err != nil {
		return err
	}
	settings, err := config.LoadHub()
	if err != nil {
		return err
	}
	restored, err := backup.Restore(ctx, placeOf(settings), input, *replace)
	if errors.Is(err, backup.ErrHasTables) {
		return fmt.Errorf("%w. Add --replace to delete that and put the backup in its place", err)
	}
	if err != nil {
		return err
	}
	tell("restored %d rows and %d files, saved by version %s on %s", restored.Rows, restored.Files, restored.Version, restored.CreatedAt.Format(time.RFC1123))
	return nil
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

func runFindHub(ctx context.Context, arguments []string, _ io.Reader, output io.Writer) error {
	if err := parse(newOptions("find-hub", output), arguments); err != nil {
		return err
	}
	socket := os.Getenv("TAILSCALE_SOCKET")
	hubs, err := find.New(&local.Client{Socket: socket, UseSocketOnly: socket != ""}).Hubs(ctx)
	if err != nil {
		return err
	}
	return json.NewEncoder(output).Encode(hubs)
}

func placeOf(settings config.Hub) backup.Place {
	return backup.Place{DatabaseURL: settings.DatabaseURL, FilesDir: settings.FilesDir}
}

func isTerminal(file *os.File) bool {
	information, err := file.Stat()
	return err == nil && information.Mode()&os.ModeCharDevice != 0
}

func tell(format string, values ...any) {
	fmt.Fprintf(os.Stderr, "tsyn: "+format+"\n", values...)
}
