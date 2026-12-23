package importer

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/importer/store"
	"github.com/xicko/tsynapse/server/internal/importer/tsync"
)

const (
	lockKey       = 748623
	finishTimeout = 15 * time.Second

	outcomeImported = "imported"
	outcomePresent  = "present"
)

var (
	errNotReady   = errors.New("this database is not ready: start the hub of this version once, then import")
	errBusy       = errors.New("another import is running")
	errEmpty      = errors.New("tsync has no data in this database: check TSYN_IMPORT_DB_NAME")
	errNoDevice   = errors.New("no device of tsync was found on the tailnet, so nothing was imported: run it without --apply to see their ids, and name them with --device old=new")
	errMiscounted = errors.New("the number of imported items does not match the records in the database")
)

type Source interface {
	Each(ctx context.Context, collection tsync.Collection, visit func(tsync.Document) error, fields ...string) error
}

type Options struct {
	Apply         bool
	Zone          *time.Location
	Devices       map[string]string
	FilesDir      string
	Retention     time.Duration
	CheckSchedule func(schedule string) error
	Progress      func(kind string, done int)
}

type Importer struct {
	Source   Source
	Contents tsync.Stores
	Database *pgxpool.Pool
	Tailnet  core.Tailnet
	Now      func() time.Time
	Options  Options
}

func (i Importer) Run(ctx context.Context) (Report, error) {
	report := Report{Applied: i.Options.Apply, Zone: i.Options.Zone.String()}
	if i.Options.Apply {
		release, err := i.lock(ctx)
		if err != nil {
			return report, err
		}
		defer release()
	}
	current, err := i.prepare(ctx)
	if err != nil {
		return report, err
	}
	defer current.close()
	err = current.importAll(ctx, &report)
	report.Finished = err == nil
	report.Remarks = append(current.remarks(&report), report.Remarks...)
	if err != nil && ctx.Err() != nil {
		err = ctx.Err()
	}
	return report, err
}

func (i Importer) lock(ctx context.Context) (release func(), err error) {
	connection, err := i.Database.Acquire(ctx)
	if err != nil {
		return nil, fmt.Errorf("reserve the import: %w", err)
	}
	queries := store.New(connection)
	locked, err := queries.LockImports(ctx, lockKey)
	if err == nil && !locked {
		err = errBusy
	}
	if err != nil {
		connection.Release()
		return nil, err
	}
	return func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), finishTimeout)
		defer cancel()
		if _, err := queries.UnlockImports(ctx, lockKey); err != nil {
			_ = connection.Conn().Close(ctx)
		}
		connection.Release()
	}, nil
}

type run struct {
	Importer
	queries       *store.Queries
	records       map[string]map[string]string
	devices       directory
	settings      store.ReadSettingsRow
	configs       map[string]deviceConfig
	rules         map[ruleKey]bool
	jobs          map[string]jobShape
	notifications map[notificationKey]bool
	shelf         *shelf
	matched       int
	unmatched     []string
	planned       int64
	activeJobs    int
}

func (i Importer) prepare(ctx context.Context) (*run, error) {
	current := &run{Importer: i, records: map[string]map[string]string{}}
	err := pgx.BeginTxFunc(ctx, i.Database, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly},
		func(transaction pgx.Tx) error { return current.load(ctx, store.New(transaction)) })
	if err != nil {
		return nil, fmt.Errorf("read tsynapse: %w", err)
	}
	if err := current.matchDevices(ctx); err != nil {
		return nil, errors.Join(err, current.shelf.close())
	}
	if i.Options.Apply {
		current.queries = store.New(i.Database)
	}
	return current, nil
}

func (r *run) load(ctx context.Context, queries *store.Queries) error {
	ready, err := queries.IsReady(ctx)
	if err != nil {
		return err
	}
	if !ready {
		return errNotReady
	}
	for _, load := range []func(context.Context, *store.Queries) error{
		r.loadRecords, r.loadDevices, r.loadRules, r.loadJobs, r.loadNotifications, r.loadShelf,
	} {
		if err := load(ctx, queries); err != nil {
			return err
		}
	}
	return nil
}

func (r *run) loadRecords(ctx context.Context, queries *store.Queries) error {
	records, err := queries.ListRecords(ctx)
	if err != nil {
		return err
	}
	for _, record := range records {
		r.remember(record.Kind, record.SourceID, recordedBefore)
	}
	r.settings, err = queries.ReadSettings(ctx)
	return err
}

func (r *run) loadShelf(ctx context.Context, queries *store.Queries) error {
	id, err := queries.GetFileStoreID(ctx)
	if err != nil {
		return err
	}
	r.shelf, err = openShelf(r.Options.FilesDir, id)
	return err
}

func (r *run) close() {
	_ = r.shelf.close()
}

type old struct {
	settings []tsync.OldSettings
	configs  []tsync.DeviceConfig
	rules    []tsync.BlockRule
	jobs     []tsync.Job
	files    []tsync.File
	senders  map[string]bool
}

func (r *run) read(ctx context.Context) (old, error) {
	found, zone := old{senders: map[string]bool{}}, r.Options.Zone
	for _, step := range []struct {
		collection tsync.Collection
		keep       func(tsync.Document)
		fields     []string
	}{
		{tsync.Settings, func(item tsync.Document) { found.settings = append(found.settings, item.OldSettings()) }, nil},
		{tsync.DeviceConfigs, func(item tsync.Document) { found.configs = append(found.configs, item.DeviceConfig()) }, nil},
		{tsync.BlockRules, func(item tsync.Document) { found.rules = append(found.rules, item.BlockRule(zone)) }, nil},
		{tsync.Jobs, func(item tsync.Document) { found.jobs = append(found.jobs, item.Job(zone)) }, nil},
		{tsync.Files, func(item tsync.Document) { found.files = append(found.files, item.File(zone)) }, nil},
		{tsync.Notifications, func(item tsync.Document) { found.senders[item.DeviceID()] = true }, []string{"tailscaleId"}},
	} {
		err := r.Source.Each(ctx, step.collection, func(item tsync.Document) error {
			step.keep(item)
			return nil
		}, step.fields...)
		if err != nil {
			return old{}, err
		}
	}
	return found, nil
}

func (r *run) importAll(ctx context.Context, report *Report) error {
	found, err := r.read(ctx)
	if err != nil {
		return err
	}
	if err := r.checkDevices(found); err != nil {
		return err
	}
	if err := r.prepareShelf(); err != nil {
		return err
	}
	before, err := r.countImported(ctx)
	if err != nil {
		return err
	}
	for _, kind := range []string{kindSettings, kindDevices, kindMuted, kindRules, kindJobs, kindFiles, kindNotifications} {
		section := &Section{Kind: kind}
		report.Sections = append(report.Sections, section)
		if err := r.importKind(ctx, section, found); err != nil {
			return err
		}
	}
	if r.queries != nil {
		if err := r.repeatLostFiles(ctx, report.section(kindFiles), found.files); err != nil {
			return err
		}
	}
	return r.checkCounts(ctx, report, before)
}

func (r *run) importKind(ctx context.Context, section *Section, found old) error {
	switch section.Kind {
	case kindSettings:
		return takeEach(ctx, r, section, found.settings, func(item tsync.OldSettings) string { return item.ID }, r.takeSettings)
	case kindDevices:
		return takeEach(ctx, r, section, found.configs, func(item tsync.DeviceConfig) string { return item.ID }, r.takeConfig)
	case kindMuted:
		return takeEach(ctx, r, section, found.muted(), func(item string) string { return item }, r.takeMuted)
	case kindRules:
		return takeEach(ctx, r, section, found.rules, func(item tsync.BlockRule) string { return item.ID }, r.takeRule)
	case kindJobs:
		return takeEach(ctx, r, section, found.jobs, func(item tsync.Job) string { return item.ID }, r.takeJob)
	case kindFiles:
		return takeEach(ctx, r, section, found.files, func(item tsync.File) string { return item.ID }, r.takeFile)
	default:
		return r.takeNotifications(ctx, section)
	}
}

func (r *run) countImported(ctx context.Context) (map[string]store.CountRecordsRow, error) {
	rows, err := store.New(r.Database).CountRecords(ctx)
	if err != nil {
		return nil, fmt.Errorf("count the imported items: %w", err)
	}
	counts := map[string]store.CountRecordsRow{}
	for _, row := range rows {
		counts[row.Kind] = row
	}
	return counts, nil
}

func (r *run) checkCounts(ctx context.Context, report *Report, before map[string]store.CountRecordsRow) error {
	after, err := r.countImported(ctx)
	if err != nil {
		return err
	}
	found := 0
	for _, section := range report.Sections {
		found += section.Found
		counted := after[section.Kind]
		section.Gone = int(counted.Imported - counted.Kept)
		added := int(counted.Imported - before[section.Kind].Imported)
		if r.Options.Apply && added != section.Imported {
			return fmt.Errorf("%w: %s, %d instead of %d", errMiscounted, section.Kind, added, section.Imported)
		}
		if section.Gone > 0 {
			report.Remarks = append(report.Remarks, fmt.Sprintf(
				"%s: %d imported items are no longer in tsynapse. They were deleted or expired there and are not imported again.", section.Kind, section.Gone))
		}
	}
	if found == 0 {
		return errEmpty
	}
	return nil
}
