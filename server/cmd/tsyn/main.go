package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/hub"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/news"
	"github.com/xicko/tsynapse/server/internal/version"
)

const usage = `tsyn connects the computers and phones on a tailnet.

Usage:
  tsyn hub       run the hub
  tsyn node      run a node that links this computer to the hub
  tsyn news      print what is new from other devices, for the desktop app
  tsyn openapi   print the API description
  tsyn version   print the version
`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:], os.Stdin, os.Stdout)
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, "tsyn:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, arguments []string, input io.Reader, output io.Writer) error {
	command := ""
	if len(arguments) == 1 {
		command = arguments[0]
	}
	switch command {
	case "hub":
		return runHub(ctx)
	case "node":
		return runNode(ctx, input)
	case "news":
		return runNews(ctx, input, output)
	case "openapi":
		return printDocument(output)
	case "version":
		_, err := fmt.Fprintln(output, version.Current())
		return err
	default:
		_, err := fmt.Fprint(output, usage)
		return err
	}
}

func runHub(ctx context.Context) error {
	settings, err := config.LoadHub()
	if err != nil {
		return err
	}
	return hub.Start(ctx, settings, newLogger(settings.LogLevel))
}

func runNode(ctx context.Context, input io.Reader) error {
	settings, err := config.LoadNode()
	if err != nil {
		return err
	}
	ctx, stop := untilInputEnds(ctx, settings, input)
	defer stop()
	logger := newLogger(settings.LogLevel)
	running, err := node.New(ctx, settings, executors(settings, logger), logger)
	if err != nil {
		return err
	}
	return running.Run(ctx)
}

func runNews(ctx context.Context, input io.Reader, output io.Writer) error {
	settings, err := config.LoadNode()
	if err != nil {
		return err
	}
	ctx, stop := untilInputEnds(ctx, settings, input)
	defer stop()
	log.SetOutput(io.Discard)
	watcher, err := news.New(settings, output, newLogger(settings.LogLevel))
	if err != nil {
		return err
	}
	return watcher.Run(ctx)
}

func untilInputEnds(ctx context.Context, settings config.Node, input io.Reader) (context.Context, context.CancelFunc) {
	ctx, stop := context.WithCancel(ctx)
	if settings.StopWithInput {
		go func() {
			_, _ = io.Copy(io.Discard, input)
			stop()
		}()
	}
	return ctx, stop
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

func newLogger(level slog.Level) *slog.Logger {
	return slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: level}))
}
