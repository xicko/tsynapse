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

const (
	appliedTable  = "goose_db_version"
	breakingTable = "breaking_migrations"
)

type querier interface {
	Query(ctx context.Context, statement string, arguments ...any) (pgx.Rows, error)
}

func AppliedVersions(ctx context.Context, connection querier) ([]int64, error) {
	isThere, err := hasTable(ctx, connection, appliedTable)
	if err != nil || !isThere {
		return nil, err
	}
	return listVersions(ctx, connection, "SELECT version_id FROM goose_db_version WHERE is_applied AND version_id > 0 ORDER BY version_id")
}

func BreakingVersions(ctx context.Context, connection querier) ([]int64, error) {
	isThere, err := hasTable(ctx, connection, breakingTable)
	if err != nil {
		return nil, err
	}
	if !isThere {
		return AppliedVersions(ctx, connection)
	}
	return listVersions(ctx, connection, "SELECT version FROM breaking_migrations ORDER BY version")
}

func hasTable(ctx context.Context, connection querier, name string) (bool, error) {
	tables, err := connection.Query(ctx, "SELECT 1 FROM pg_tables WHERE schemaname = 'public' AND tablename = $1", name)
	if err != nil {
		return false, fmt.Errorf("look for the table %s: %w", name, err)
	}
	found, err := pgx.CollectRows(tables, pgx.RowTo[int])
	if err != nil {
		return false, fmt.Errorf("look for the table %s: %w", name, err)
	}
	return len(found) > 0, nil
}

func listVersions(ctx context.Context, connection querier, statement string) ([]int64, error) {
	rows, err := connection.Query(ctx, statement)
	if err != nil {
		return nil, fmt.Errorf("list applied migrations: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowTo[int64])
}

func CheckVersions(applied, breaking []int64) error {
	unknown, err := UnknownVersions(applied)
	if err != nil || len(unknown) == 0 {
		return err
	}
	known, err := knownVersions()
	if err != nil {
		return err
	}
	if lacking := without(known, applied); len(lacking) > 0 {
		return fmt.Errorf("%w: this one does not know the migration %d, and the database lacks %d", ErrNewer, unknown[0], lacking[0])
	}
	for _, version := range unknown {
		if slices.Contains(breaking, version) {
			return fmt.Errorf("%w: this one cannot run with the migration %d", ErrNewer, version)
		}
	}
	return nil
}

func UnknownVersions(applied []int64) ([]int64, error) {
	known, err := knownVersions()
	if err != nil {
		return nil, err
	}
	return without(applied, known), nil
}

func without(versions, others []int64) []int64 {
	return slices.DeleteFunc(slices.Clone(versions), func(version int64) bool { return slices.Contains(others, version) })
}

func CheckFits(ctx context.Context, url string) error {
	connection, err := pgx.Connect(ctx, url)
	if err != nil {
		return fmt.Errorf("reach the database: %w", err)
	}
	applied, appliedErr := AppliedVersions(ctx, connection)
	breaking, breakingErr := BreakingVersions(ctx, connection)
	if err := errors.Join(appliedErr, breakingErr, connection.Close(ctx)); err != nil {
		return err
	}
	return CheckVersions(applied, breaking)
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
	return apply(ctx, settings, migrations, goose.WithExcludeVersions(without(known, applied)))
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
