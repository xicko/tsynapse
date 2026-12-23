package database

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/pressly/goose/v3"
)

var ErrNewer = errors.New("a newer version of tsynapse changed this database")

type querier interface {
	Query(ctx context.Context, statement string, arguments ...any) (pgx.Rows, error)
}

func AppliedVersions(ctx context.Context, connection querier) ([]int64, error) {
	tables, err := connection.Query(ctx, "SELECT 1 FROM pg_tables WHERE schemaname = 'public' AND tablename = 'goose_db_version'")
	if err != nil {
		return nil, fmt.Errorf("look for applied migrations: %w", err)
	}
	found, err := pgx.CollectRows(tables, pgx.RowTo[int])
	if err != nil || len(found) == 0 {
		return nil, err
	}
	rows, err := connection.Query(ctx, "SELECT version_id FROM goose_db_version WHERE is_applied AND version_id > 0 ORDER BY version_id")
	if err != nil {
		return nil, fmt.Errorf("list applied migrations: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowTo[int64])
}

func CheckVersions(applied []int64) error {
	known, err := knownVersions()
	if err != nil {
		return err
	}
	for _, version := range applied {
		if !slices.Contains(known, version) {
			return fmt.Errorf("%w: this one does not know the migration %d", ErrNewer, version)
		}
	}
	return nil
}

func CheckFits(ctx context.Context, url string) error {
	connection, err := pgx.Connect(ctx, url)
	if err != nil {
		return fmt.Errorf("reach the database: %w", err)
	}
	applied, err := AppliedVersions(ctx, connection)
	if err := errors.Join(err, connection.Close(ctx)); err != nil {
		return err
	}
	return CheckVersions(applied)
}

func MigrateLike(ctx context.Context, settings *pgx.ConnConfig, applied []int64) error {
	known, err := knownVersions()
	if err != nil {
		return err
	}
	migrations, err := Migrations()
	if err != nil {
		return fmt.Errorf("read migrations: %w", err)
	}
	later := slices.DeleteFunc(known, func(version int64) bool { return slices.Contains(applied, version) })
	return apply(ctx, settings, migrations, goose.WithExcludeVersions(later))
}

func MigrateFully(ctx context.Context, settings *pgx.ConnConfig) error {
	migrations, err := Migrations()
	if err != nil {
		return fmt.Errorf("read migrations: %w", err)
	}
	return apply(ctx, settings, migrations)
}

func knownVersions() ([]int64, error) {
	migrations, err := Migrations()
	if err != nil {
		return nil, fmt.Errorf("read migrations: %w", err)
	}
	entries, err := fs.ReadDir(migrations, ".")
	if err != nil {
		return nil, fmt.Errorf("list migrations: %w", err)
	}
	versions := make([]int64, 0, len(entries))
	for _, entry := range entries {
		version, err := goose.NumericComponent(entry.Name())
		if err != nil {
			return nil, fmt.Errorf("read the version of %s: %w", entry.Name(), err)
		}
		versions = append(versions, version)
	}
	return versions, nil
}
