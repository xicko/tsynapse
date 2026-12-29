//go:build !nohub

package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/xicko/tsynapse/server/internal/backup"
	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/version"
)

const megabyte = 1 << 20

func placeOf(settings config.Hub) backup.Place {
	return backup.Place{DatabaseURL: settings.DatabaseURL, FilesDir: settings.FilesDir, Unsaved: settings.Unsaved()}
}

func runBackup(ctx context.Context, arguments []string, _ io.Reader, output io.Writer) error {
	options := newOptions("backup", os.Stderr)
	reason := options.String("keep", "", "keep it beside the files of the hub without copying them, and print its name, which ends with this `reason`, such as before-update")
	onlySize := options.Bool("size", false, "save nothing, print about how many bytes a backup needs")
	if err := parse(options, arguments); err != nil {
		return err
	}
	if *reason == "" && !*onlySize && isTerminal(output) {
		return errors.New("a backup is not text. Send it to a file: tsyn backup > tsynapse.tar")
	}
	settings, err := config.LoadHub()
	if err != nil {
		return err
	}
	switch {
	case *onlySize:
		size, err := backup.Measure(ctx, placeOf(settings))
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(output, size)
		return err
	case *reason != "":
		return keepBackup(ctx, settings, *reason, output)
	}
	saved, err := backup.Save(ctx, placeOf(settings), output, version.Current(), time.Now())
	if err != nil {
		return err
	}
	tellSaved(saved)
	return nil
}

func keepBackup(ctx context.Context, settings config.Hub, reason string, output io.Writer) (err error) {
	vault, err := backup.OpenVault(backup.HubVault(settings.FilesDir))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, vault.Close()) }()
	saved, err := vault.Save(ctx, placeOf(settings), backup.Request{Reason: reason, Version: version.Current(), Now: time.Now()})
	if err != nil {
		return err
	}
	tellSaved(saved.Summary)
	_, err = fmt.Fprintln(output, saved.Name)
	return err
}

func tellSaved(saved backup.Summary) {
	for _, id := range saved.Lost {
		say("the content of the file %s is missing on disk, so the backup does not have it", id)
	}
	say("saved %d rows and %d files", saved.Rows, saved.Files)
}

func runBackups(_ context.Context, arguments []string, _ io.Reader, output io.Writer) error {
	if err := parse(newOptions("backups", os.Stderr), arguments); err != nil {
		return err
	}
	settings, err := config.LoadHub()
	if err != nil {
		return err
	}
	vault, err := backup.OpenVault(backup.HubVault(settings.FilesDir))
	if err != nil {
		return err
	}
	return errors.Join(listBackups(vault, output), vault.Close())
}

func listBackups(vault *backup.Vault, output io.Writer) error {
	kept, err := vault.List(time.Now())
	if err != nil {
		return err
	}
	if len(kept) == 0 {
		say("there is no backup yet")
		return nil
	}
	table := tabwriter.NewWriter(output, 0, 0, 2, ' ', 0)
	for _, one := range kept {
		size := (one.Size + megabyte - 1) / megabyte
		if _, err := fmt.Fprintf(table, "%s\t%s\t%d MB\n", one.Name, one.CreatedAt.Format(time.RFC1123), size); err != nil {
			return err
		}
	}
	return table.Flush()
}

func runRestore(ctx context.Context, arguments []string, input io.Reader, _ io.Writer) (err error) {
	options := newOptions("restore", os.Stderr)
	replace := options.Bool("replace", false, "delete what the hub holds now")
	kept := options.String("kept", "", "restore the backup with this `name` that the hub keeps, not standard input")
	withoutMissing := options.Bool("without-missing", false, "continue when the content of some files is missing or damaged, and leave these files out")
	if err := parse(options, arguments); err != nil {
		return err
	}
	settings, err := config.LoadHub()
	if err != nil {
		return err
	}
	if *kept != "" {
		file, err := openKept(settings, *kept)
		if err != nil {
			return err
		}
		defer func() { _ = file.Close() }()
		input = file
	}
	restored, err := backup.Restore(ctx, placeOf(settings), input, backup.Options{Replace: *replace, WithoutMissing: *withoutMissing})
	switch {
	case errors.Is(err, backup.ErrHasTables):
		return fmt.Errorf("%w. Add --replace to delete that and put the backup in its place", err)
	case errors.As(err, new(*backup.MissingError)):
		return fmt.Errorf("%w. Nothing was changed. Add --without-missing to restore everything else", err)
	case errors.Is(err, backup.ErrTooNew):
		return fmt.Errorf("%w. Nothing was changed. Update the hub, then restore the backup again", err)
	case err != nil:
		return err
	}
	tellRestored(restored)
	tellAllowed(restored.Allowed, settings.TrustedNodes)
	return nil
}

func openKept(settings config.Hub, name string) (*os.File, error) {
	vault, err := backup.OpenVault(backup.HubVault(settings.FilesDir))
	if err != nil {
		return nil, err
	}
	file, err := vault.Open(name)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("%s: %w", name, err), vault.Close())
	}
	return file, vault.Close()
}

func tellAllowed(allowed backup.Allowed, trusted config.TrustedNodes) {
	for _, computer := range allowed.Computers {
		say("%s is trusted with: %s", computer.Name, strings.Join(computer.Capabilities, ", "))
	}
	for _, capability := range slices.Sorted(maps.Keys(trusted)) {
		named := slices.Concat(trusted[capability].IDs, trusted[capability].Names)
		say("TSYN_TRUSTED_NODES in hub.env trusts with %s: %s", capability, strings.Join(named, ", "))
	}
	if len(allowed.Phones) > 0 {
		say("agents may use for tests: %s", strings.Join(allowed.Phones, ", "))
	}
	if len(allowed.Computers)+len(allowed.Phones) > 0 {
		say("this may be more than before the restore. Take back in the app, under Devices, what you no longer want")
	}
	if len(allowed.WithoutAccess) > 0 {
		say("still without access to the hub: %s", strings.Join(allowed.WithoutAccess, ", "))
	}
	if !allowed.KnowsLostPhones {
		say("a phone that lost its access after this backup was saved can use the hub again. Take its access away in the app, under Devices")
	}
	if allowed.Commands > 0 {
		say("%d saved commands wait for a new yes in the app", allowed.Commands)
	}
	if allowed.Rules > 0 {
		say("%d commands that agents could always run ask again, until you turn them on in the app", allowed.Rules)
	}
}

func tellRestored(restored backup.Summary) {
	say("restored %d rows and %d files, saved by version %s on %s", restored.Rows, restored.Files, restored.Version, restored.CreatedAt.Format(time.RFC1123))
	if len(restored.Lost) > 0 {
		say("%d files are not back, because their content is missing or damaged", len(restored.Lost))
	}
	if len(restored.LeftOut) > 0 {
		say("a newer version saved this backup. What this version does not know is left out: %s", strings.Join(restored.LeftOut, ", "))
	}
	if len(restored.Unsaved) > 0 {
		say("a backup never holds the settings in hub.env and the keys. The hub that saved this one had these, check that this one has them too: %s", strings.Join(restored.Unsaved, ", "))
	}
}
