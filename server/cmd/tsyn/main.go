package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/hub"
	"github.com/xicko/tsynapse/server/internal/licenses"
	"github.com/xicko/tsynapse/server/internal/logfile"
	"github.com/xicko/tsynapse/server/internal/node/deliveries"
	"github.com/xicko/tsynapse/server/internal/node/news"
	"github.com/xicko/tsynapse/server/internal/node/seat"
	"github.com/xicko/tsynapse/server/internal/node/send"
)

const deliveryPatience = 15 * time.Second

const usage = `tsyn connects the computers and phones on a tailnet.

Usage:
  tsyn hub            run the hub
  tsyn node           run a node that links this computer to the hub
  tsyn news           print what is new from other devices, for the desktop app
  tsyn deliver        send what the desktop app hands over, for the desktop app
  tsyn send           send files to a device, or to all of them
  tsyn copy           share a text with the clipboards of all your devices
  tsyn paste          print what was copied last on any of them
  tsyn find-hub       list the hubs on the devices of this tailnet, as JSON
  tsyn install        run the node whenever this computer is on
  tsyn uninstall      remove the node and everything that belongs to it
  tsyn migrate        prepare the database for this version, as the hub does at its start
  tsyn backup         write the data of the hub to standard output
  tsyn backups        list the backups that the hub keeps
  tsyn copies         list the copies of backups on this computer, or write one to a file
  tsyn restore        read a backup from standard input
  tsyn health         ask the hub on this computer if it is ready
  tsyn status         print how the hub on this computer is doing
  tsyn tell           run a command and tell your devices when it has ended
  tsyn watch-agents   let agents in terminals tell your devices when they wait or are done
  tsyn heavy          run a heavy command when it is its turn on this computer
  tsyn try-limit      start a load, limit it like an agent and print what it took
  tsyn openapi        print the API description
  tsyn licenses       print the licenses of the programs inside
  tsyn version        print the version

"tsyn install --help" lists the options of a command.
`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:], os.Stdin, os.Stdout)
	stop()
	if err != nil {
		code, isSaid := exitCode(err)
		if !isSaid {
			fmt.Fprintln(os.Stderr, "tsyn:", err)
		}
		os.Exit(code)
	}
}

func run(ctx context.Context, arguments []string, input io.Reader, output io.Writer) error {
	command := ""
	if len(arguments) > 0 {
		command = arguments[0]
	}
	if start, takesOptions := commands[command]; takesOptions {
		err := start(ctx, arguments[1:], input, output)
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	start, isKnown := withoutOptions[command]
	switch {
	case !isKnown:
		return fmt.Errorf("there is no command %q. \"tsyn --help\" lists all of them", command)
	case len(arguments) > 1:
		return fmt.Errorf("%s takes no options", command)
	default:
		return start(ctx, input, output)
	}
}

var withoutOptions = map[string]func(ctx context.Context, input io.Reader, output io.Writer) error{
	"":         printText(usage),
	"help":     printText(usage),
	"--help":   printText(usage),
	"-h":       printText(usage),
	"licenses": printText(licenses.Text()),
	"version": func(_ context.Context, _ io.Reader, output io.Writer) error {
		_, err := fmt.Fprintln(output, thisProgram.release)
		return err
	},
	"openapi": func(_ context.Context, _ io.Reader, output io.Writer) error { return printDocument(output) },
	"hub":     func(ctx context.Context, _ io.Reader, _ io.Writer) error { return runHub(ctx) },
	"news":    runNews,
	"deliver": runDeliver,
}

func printText(text string) func(context.Context, io.Reader, io.Writer) error {
	return func(_ context.Context, _ io.Reader, output io.Writer) error {
		_, err := fmt.Fprint(output, text)
		return err
	}
}

func runHub(ctx context.Context) error {
	settings, err := config.LoadHub()
	if err != nil {
		return err
	}
	return hub.Start(ctx, settings, newLogger(settings.LogLevel, os.Stderr))
}

func runNews(ctx context.Context, input io.Reader, output io.Writer) error {
	settings, err := config.LoadNode()
	if err != nil {
		return err
	}
	settings.StateDir = configFolder()
	log.SetOutput(io.Discard)
	nodeTellsFiles := func() bool { return settings.ReceiveDir != "" && !seat.ServiceRuns(configFolder()) }
	watcher, err := news.New(settings, newsMemory(settings.HubURL), nodeTellsFiles, output, newLogger(settings.LogLevel, os.Stderr))
	if err != nil {
		return err
	}
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	if settings.StopWithInput {
		go func() {
			watcher.Listen(ctx, input)
			stop()
		}()
	}
	return watcher.Run(ctx)
}

func runDeliver(ctx context.Context, input io.Reader, output io.Writer) error {
	settings, err := config.LoadNode()
	if err != nil {
		return err
	}
	settings.StateDir = configFolder()
	log.SetOutput(io.Discard)
	logger := newLogger(settings.LogLevel, os.Stderr)
	sender, err := send.New(send.Options{
		Settings: settings,
		Patience: deliveryPatience,
		Report:   func(send.Progress) {},
		Wait:     func(error) {},
		Logger:   logger,
	})
	if err != nil {
		return err
	}
	deliveries.Run(ctx, sender, input, output, logger)
	return nil
}

func newsMemory(hubURL string) string {
	folder := configFolder()
	if folder == "" {
		return ""
	}
	hub := sha256.Sum256([]byte(hubURL))
	return filepath.Join(folder, fmt.Sprintf("news-%x.json", hub[:6]))
}

func configFolder() string {
	folder, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(folder, "tsynapse")
}

func printDocument(output io.Writer) error {
	document, err := hub.Document()
	if err != nil {
		return fmt.Errorf("describe the API: %w", err)
	}
	var indented json.RawMessage = document
	encoder := json.NewEncoder(output)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false)
	return encoder.Encode(indented)
}

func newLogger(level slog.Level, output io.Writer) *slog.Logger {
	return slog.New(logfile.NewHandler(output, level))
}
