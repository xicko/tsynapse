package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/licenses"
	"github.com/xicko/tsynapse/server/internal/logfile"
	"github.com/xicko/tsynapse/server/internal/node/deliveries"
	"github.com/xicko/tsynapse/server/internal/node/files"
	"github.com/xicko/tsynapse/server/internal/node/news"
	"github.com/xicko/tsynapse/server/internal/node/seat"
	"github.com/xicko/tsynapse/server/internal/node/send"
)

const deliveryPatience = 15 * time.Second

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
	case len(arguments) == 2 && isHelp(arguments[1]):
		explain(output, command, "")
		return nil
	case len(arguments) > 1:
		return fmt.Errorf("%s takes no options", command)
	default:
		return start(ctx, input, output)
	}
}

var withoutOptions = map[string]func(ctx context.Context, input io.Reader, output io.Writer) error{
	"":         printText(usage()),
	"help":     printText(usage()),
	"--help":   printText(usage()),
	"-h":       printText(usage()),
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
	var opened *files.Fetcher
	open := sync.OnceValues(func() (deliveries.Fetcher, error) {
		var err error
		opened, err = files.OpenFetcher(settings, logger)
		return opened, err
	})
	deliveries.Run(ctx, sender, open, input, output, logger)
	if opened != nil {
		opened.Close()
	}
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

func newLogger(level slog.Level, output io.Writer) *slog.Logger {
	return slog.New(logfile.NewHandler(output, level))
}
