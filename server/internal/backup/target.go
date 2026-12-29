package backup

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/backup/store"
	"github.com/xicko/tsynapse/server/internal/database"
)

const (
	maintenanceDatabase = "postgres"
	newSuffix           = "_restore"
	oldSuffix           = "_replaced"
	trialSuffix         = "_trial"
	cleanupTimeout      = 30 * time.Second
)

var (
	ErrInUse     = errors.New("something is connected to the database, stop the hub first")
	ErrHasTables = errors.New("the database already holds the data of a hub")
)

type target struct {
	settings    *pgx.ConnConfig
	maintenance *pgx.Conn
	suffix      string
	present     present
	finished    bool
}

func openTarget(ctx context.Context, url string, replace bool) (*target, error) {
	settings, err := connectionSettings(url)
	if err != nil {
		return nil, err
	}
	found, err := checkTarget(ctx, settings, replace)
	if err != nil {
		return nil, err
	}
	opened, err := connectTarget(ctx, settings, newSuffix)
	if err != nil {
		return nil, err
	}
	opened.present = found
	return opened, nil
}

func openTrial(ctx context.Context, url string) (*target, error) {
	settings, err := connectionSettings(url)
	if err != nil {
		return nil, err
	}
	return connectTarget(ctx, settings, trialSuffix)
}

func connectTarget(ctx context.Context, settings *pgx.ConnConfig, suffix string) (*target, error) {
	maintenance, err := pgx.ConnectConfig(ctx, withDatabase(settings, maintenanceDatabase))
	if err != nil {
		return nil, fmt.Errorf("reach the database server: %w", err)
	}
	return &target{settings: settings, maintenance: maintenance, suffix: suffix}, nil
}

func checkTarget(ctx context.Context, settings *pgx.ConnConfig, replace bool) (found present, err error) {
	err = inspect(ctx, settings, func(queries *store.Queries) error {
		columns, err := queries.ListColumns(ctx)
		if err != nil {
			return fmt.Errorf("list the tables: %w", err)
		}
		if len(columns) > 0 && !replace {
			return ErrHasTables
		}
		found = whatIsThere(ctx, queries, columns)
		return nil
	})
	return found, err
}

func (t *target) checkUnused(ctx context.Context) error {
	return inspect(ctx, t.settings, func(*store.Queries) error { return nil })
}

func inspect(ctx context.Context, settings *pgx.ConnConfig, look func(queries *store.Queries) error) error {
	connection, err := pgx.ConnectConfig(ctx, settings)
	if err != nil {
		return fmt.Errorf("reach the database: %w", err)
	}
	defer func() { _ = connection.Close(context.WithoutCancel(ctx)) }()
	queries := store.New(connection)
	others, err := queries.CountOtherClients(ctx)
	if err != nil {
		return fmt.Errorf("look for other connections: %w", err)
	}
	if others > 0 {
		return ErrInUse
	}
	return look(queries)
}

func withDatabase(settings *pgx.ConnConfig, name string) *pgx.ConnConfig {
	changed := settings.Copy()
	changed.Database = name
	return changed
}

func (t *target) name(suffix string) string {
	return pgx.Identifier{t.settings.Database + suffix}.Sanitize()
}

func (t *target) prepare(ctx context.Context, migrations []int64) error {
	statements := []string{
		"DROP DATABASE IF EXISTS " + t.name(t.suffix) + " WITH (FORCE)",
		"CREATE DATABASE " + t.name(t.suffix),
	}
	if t.suffix == newSuffix {
		statements = slices.Insert(statements, 0, "DROP DATABASE IF EXISTS "+t.name(oldSuffix)+" WITH (FORCE)")
	}
	for _, statement := range statements {
		if _, err := t.maintenance.Exec(ctx, statement); err != nil {
			return fmt.Errorf("prepare a new database: %w", err)
		}
	}
	return database.MigrateLike(ctx, t.fresh(), migrations)
}

func (t *target) fresh() *pgx.ConnConfig {
	return withDatabase(t.settings, t.settings.Database+t.suffix)
}

func (t *target) load(ctx context.Context, fill func(ctx context.Context, transaction pgx.Tx) error) (err error) {
	connection, err := pgx.ConnectConfig(ctx, t.fresh())
	if err != nil {
		return fmt.Errorf("reach the new database: %w", err)
	}
	defer func() { err = errors.Join(err, connection.Close(context.WithoutCancel(ctx))) }()
	return pgx.BeginFunc(ctx, connection, func(transaction pgx.Tx) error { return fill(ctx, transaction) })
}

func (t *target) migrate(ctx context.Context) error {
	return database.MigrateFully(ctx, t.fresh())
}

func (t *target) swap(ctx context.Context) error {
	err := pgx.BeginFunc(ctx, t.maintenance, func(transaction pgx.Tx) error {
		if _, err := transaction.Exec(ctx, "ALTER DATABASE "+t.name("")+" RENAME TO "+t.name(oldSuffix)); err != nil {
			return err
		}
		_, err := transaction.Exec(ctx, "ALTER DATABASE "+t.name(t.suffix)+" RENAME TO "+t.name(""))
		return err
	})
	if err != nil {
		return fmt.Errorf("put the new database in place: %w", err)
	}
	t.finished = true
	return nil
}

func (t *target) dropReplaced(ctx context.Context) error {
	if _, err := t.maintenance.Exec(ctx, "DROP DATABASE "+t.name(oldSuffix)+" WITH (FORCE)"); err != nil {
		return fmt.Errorf("the backup is restored, but the database before it is still there as %s: %w", t.name(oldSuffix), err)
	}
	return nil
}

func (t *target) discard() {
	if t.finished {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), cleanupTimeout)
	defer cancel()
	_, _ = t.maintenance.Exec(ctx, "DROP DATABASE IF EXISTS "+t.name(t.suffix)+" WITH (FORCE)")
}

func (t *target) close() {
	ctx, cancel := context.WithTimeout(context.Background(), cleanupTimeout)
	defer cancel()
	_ = t.maintenance.Close(ctx)
}
