package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
	"tailscale.com/client/local"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/database"
	"github.com/xicko/tsynapse/server/internal/importer"
	"github.com/xicko/tsynapse/server/internal/importer/tsync"
	"github.com/xicko/tsynapse/server/internal/jobs/cron"
)

const (
	importUsage = `tsyn import-tsync copies the data of tsync into tsynapse. It only reads from tsync.

Run it on the computer of the hub, as the user of the hub, with the TSYN_ settings of the hub.
The hub must have started once before.

Usage:
  tsyn import-tsync [flags]

Flags:
  --apply                 do the import. Without it, only show what would be imported
  --storage DIRECTORY     the storage folder of tsync-server (default ` + defaultStorage + `)
  --time-zone ZONE        the time zone of the computer that runs tsync-server, such as Europe/London
  --device OLD=NEW        treat the device OLD of tsync as the device NEW of tsynapse. Can be repeated

Settings:
  TSYN_IMPORT_MONGO_URI            the address of the MongoDB of tsync, with its password.
                                   Without it, the address is read from standard input
  TSYN_IMPORT_DB_NAME              the name of the database, if it is not in the address
  TSYN_IMPORT_SUPABASE_URL         where tsync keeps files smaller than 50 MB
  TSYN_IMPORT_SUPABASE_SECRET_KEY  the key for it
`
	defaultStorage   = "/var/tsync/storage"
	longestAddress   = 16 << 10
	progressInterval = 5 * time.Second
)

var (
	errNoAddress = errors.New("set TSYN_IMPORT_MONGO_URI, or write the address of the MongoDB of tsync to standard input")
	errTyped     = errors.New("the address of the MongoDB of tsync holds a password, so it is not read from the keyboard, where it would be shown. Set TSYN_IMPORT_MONGO_URI or send it through a pipe")
	errNoZone    = errors.New("the time zone of this computer is not known. Name the one of the computer that runs tsync-server, such as --time-zone Europe/London")
	errHalfKey   = errors.New("TSYN_IMPORT_SUPABASE_URL and TSYN_IMPORT_SUPABASE_SECRET_KEY belong together: set both or none")
)

type importSecrets struct {
	MongoURI    string `env:"MONGO_URI,unset"`
	Database    string `env:"DB_NAME"`
	SupabaseURL string `env:"SUPABASE_URL"`
	SupabaseKey string `env:"SUPABASE_SECRET_KEY,unset"`
}

type importFlags struct {
	apply   bool
	storage string
	zone    string
	devices map[string]string
}

func runImport(ctx context.Context, arguments []string, input io.Reader, output io.Writer) error {
	secrets, err := env.ParseAsWithOptions[importSecrets](env.Options{Prefix: "TSYN_IMPORT_"})
	if err != nil {
		return fmt.Errorf("read the settings of the import: %w", err)
	}
	chosen, err := parseImportFlags(arguments)
	if errors.Is(err, flag.ErrHelp) {
		_, err := fmt.Fprint(output, importUsage)
		return err
	}
	if err != nil {
		return err
	}
	settings, err := config.LoadHub()
	if err != nil {
		return err
	}
	zone, err := zoneOfTsync(chosen.zone, os.Getenv("TZ"), "/etc/localtime")
	if err != nil {
		return err
	}
	contents, err := contentsOf(chosen, secrets)
	if err != nil {
		return err
	}
	address, err := addressOfTsync(secrets.MongoURI, input)
	if err != nil {
		return err
	}
	source, err := tsync.Open(address, secrets.Database)
	if err != nil {
		return err
	}
	defer func() { _ = source.Close(ctx) }()
	pool, err := database.Open(ctx, settings.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	report, err := importer.Importer{
		Source:   source,
		Contents: contents,
		Database: pool,
		Tailnet:  &local.Client{Socket: settings.TailscaleSocket, UseSocketOnly: settings.TailscaleSocket != ""},
		Now:      time.Now,
		Options: importer.Options{
			Apply:         chosen.apply,
			Zone:          zone,
			Devices:       chosen.devices,
			FilesDir:      settings.FilesDir,
			Retention:     settings.NotificationRetention,
			CheckSchedule: checkSchedule,
			Progress:      progressTo(os.Stderr, time.Now),
		},
	}.Run(ctx)
	if len(report.Sections) > 0 {
		err = errors.Join(err, report.Write(output))
	}
	return err
}

func parseImportFlags(arguments []string) (importFlags, error) {
	chosen := importFlags{devices: map[string]string{}}
	flags := flag.NewFlagSet("import-tsync", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.BoolVar(&chosen.apply, "apply", false, "")
	flags.StringVar(&chosen.storage, "storage", defaultStorage, "")
	flags.StringVar(&chosen.zone, "time-zone", "", "")
	flags.Func("device", "", func(pair string) error {
		source, target, _ := strings.Cut(pair, "=")
		if source == "" || target == "" {
			return errors.New("expected two ids, such as 1234=nAbCdEf")
		}
		if _, repeated := chosen.devices[source]; repeated {
			return errors.New("the same device of tsync is named twice")
		}
		chosen.devices[source] = target
		return nil
	})
	if err := flags.Parse(arguments); err != nil {
		return importFlags{}, err
	}
	if flags.NArg() > 0 {
		return importFlags{}, errors.New("import-tsync takes only flags. The address of the MongoDB of tsync never belongs into the command line, where other programs can read it")
	}
	return chosen, nil
}

func addressOfTsync(address string, input io.Reader) (string, error) {
	if address = strings.TrimSpace(address); address != "" {
		return address, nil
	}
	if file, isFile := input.(*os.File); isFile {
		information, err := file.Stat()
		if err != nil {
			return "", errNoAddress
		}
		if information.Mode()&fs.ModeCharDevice != 0 {
			return "", errTyped
		}
	}
	line, err := bufio.NewReader(io.LimitReader(input, longestAddress)).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", errNoAddress
	}
	if address = strings.TrimSpace(line); address == "" {
		return "", errNoAddress
	}
	return address, nil
}

func contentsOf(chosen importFlags, secrets importSecrets) (tsync.Stores, error) {
	contents := tsync.Stores{Host: tsync.Folder{Path: chosen.storage}}
	if (secrets.SupabaseURL == "") != (secrets.SupabaseKey == "") {
		return tsync.Stores{}, errHalfKey
	}
	if secrets.SupabaseURL == "" {
		return contents, nil
	}
	bucket, err := tsync.NewBucket(secrets.SupabaseURL, secrets.SupabaseKey)
	if err != nil {
		return tsync.Stores{}, err
	}
	contents.Supabase = bucket
	return contents, nil
}

func zoneOfTsync(chosen, environment, link string) (*time.Location, error) {
	name := strings.TrimPrefix(environment, ":")
	if chosen != "" {
		name = chosen
	}
	if name == "" {
		target, err := filepath.EvalSymlinks(link)
		if err != nil {
			return nil, errNoZone
		}
		_, name, _ = strings.Cut(filepath.ToSlash(target), "/zoneinfo")
		_, name, _ = strings.Cut(name, "/")
	}
	if name == "" || name == "Local" {
		return nil, errNoZone
	}
	zone, err := time.LoadLocation(name)
	if err != nil {
		return nil, fmt.Errorf("%q is not a time zone, such as Europe/London", name)
	}
	return zone, nil
}

func checkSchedule(schedule string) error {
	_, err := cron.Parse(schedule)
	return err
}

func progressTo(output io.Writer, now func() time.Time) func(kind string, done int) {
	last := now()
	return func(kind string, done int) {
		if now().Sub(last) < progressInterval {
			return
		}
		last = now()
		_, _ = fmt.Fprintf(output, "%s: %d so far\n", kind, done)
	}
}
