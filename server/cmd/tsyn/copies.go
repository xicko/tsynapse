package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"text/tabwriter"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/backup"
	"github.com/xicko/tsynapse/server/internal/node/copies"
)

const newestCopy = "newest"

type copiedBackup struct {
	backup.Kept
	hub     uuid.UUID
	isWhole bool
}

func runCopies(ctx context.Context, arguments []string, _ io.Reader, output io.Writer) error {
	options := newOptions("copies", os.Stderr)
	name := options.String("export", "", "write the backup with this `name` with all its files as one file, for hub.sh restore. \"newest\" takes the last complete one")
	withoutMissing := options.Bool("without-missing", false, "continue when some files are damaged or not on this computer, and leave them out")
	if err := parse(options, arguments); err != nil {
		return err
	}
	found, err := findCopies()
	if err != nil {
		return err
	}
	if *name == "" {
		return listCopies(found, output)
	}
	if isTerminal(output) {
		return errors.New("a backup is not text. Send it to a file: tsyn copies --export newest > tsynapse.tar")
	}
	for _, candidate := range found {
		if candidate.Name == *name || *name == newestCopy && candidate.isWhole {
			return exportCopy(ctx, candidate, output, *withoutMissing)
		}
	}
	return fmt.Errorf("%s: %w", *name, backup.ErrUnknown)
}

func findCopies() ([]copiedBackup, error) {
	base, err := copies.Folder()
	if err != nil {
		return nil, err
	}
	hubs, err := os.ReadDir(base)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("list the copies: %w", err)
	}
	var found []copiedBackup
	for _, hub := range hubs {
		id, err := uuid.Parse(hub.Name())
		if err != nil || !hub.IsDir() {
			continue
		}
		err = withCopies(id, func(vault *backup.Vault) error {
			kept, err := vault.List(time.Now())
			for _, one := range kept {
				isWhole, wholeErr := vault.IsWhole(one.Name)
				found = append(found, copiedBackup{Kept: one, hub: id, isWhole: isWhole && wholeErr == nil})
			}
			return err
		})
		if err != nil {
			return nil, err
		}
	}
	return found, nil
}

func withCopies(hub uuid.UUID, use func(vault *backup.Vault) error) (err error) {
	base, err := copies.Folder()
	if err != nil {
		return err
	}
	vault, err := backup.OpenCopies(base, hub)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, vault.Close()) }()
	return use(vault)
}

func listCopies(found []copiedBackup, output io.Writer) error {
	if len(found) == 0 {
		say("there are no copies on this computer")
		return nil
	}
	if base, err := copies.Folder(); err == nil {
		say("the copies are in %s, one folder for each hub", base)
	}
	table := tabwriter.NewWriter(output, 0, 0, 2, ' ', 0)
	for _, one := range found {
		state := "complete"
		if !one.isWhole {
			state = "files are missing"
		}
		if _, err := fmt.Fprintf(table, "%s\t%s\t%s\t%s\n", one.Name, one.CreatedAt.Format(time.RFC1123), state, one.hub); err != nil {
			return err
		}
	}
	return table.Flush()
}

func exportCopy(ctx context.Context, chosen copiedBackup, output io.Writer, withoutMissing bool) error {
	return withCopies(chosen.hub, func(vault *backup.Vault) error {
		exported, err := vault.Export(ctx, chosen.Name, output, withoutMissing)
		if errors.As(err, new(*backup.MissingError)) {
			return fmt.Errorf("%w. Add --without-missing to write everything else", err)
		}
		if err != nil {
			return fmt.Errorf("the file is not complete, delete it: %w", err)
		}
		say("wrote %s of %s with %d files", chosen.Name, exported.CreatedAt.Format(time.RFC1123), exported.Files)
		if len(exported.Lost) > 0 {
			say("%d files are not in it, because their content is damaged or not on this computer", len(exported.Lost))
		}
		return nil
	})
}
