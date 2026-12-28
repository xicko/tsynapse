//go:build nohub

package main

import (
	"context"
	"errors"
	"io"
)

var errNoHub = errors.New("this is the tsyn of the desktop app, and it has no hub inside")

func runHub(context.Context) error { return errNoHub }

func runMigrate(context.Context, []string, io.Reader, io.Writer) error { return errNoHub }

func runBackup(context.Context, []string, io.Reader, io.Writer) error { return errNoHub }

func runBackups(context.Context, []string, io.Reader, io.Writer) error { return errNoHub }

func runRestore(context.Context, []string, io.Reader, io.Writer) error { return errNoHub }

func runHealth(context.Context, []string, io.Reader, io.Writer) error { return errNoHub }

func runStatus(context.Context, []string, io.Reader, io.Writer) error { return errNoHub }

func printDocument(io.Writer) error { return errNoHub }
