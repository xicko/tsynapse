//go:build !nohub

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/hub"
)

func runHub(ctx context.Context) error {
	settings, err := config.LoadHub()
	if err != nil {
		return err
	}
	return hub.Start(ctx, settings, newLogger(settings.LogLevel, os.Stderr))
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
