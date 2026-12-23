package database_test

import (
	"errors"
	"net/url"
	"slices"
	"testing"
	"testing/fstest"
	"time"

	"github.com/xicko/tsynapse/server/internal/database"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
)

func TestTimesAreReadInUTC(t *testing.T) {
	t.Parallel()
	var now time.Time
	if err := databasetest.New(t).QueryRow(t.Context(), "SELECT now()").Scan(&now); err != nil {
		t.Fatal(err)
	}
	if now.Location() != time.UTC {
		t.Fatalf("location = %v, want UTC", now.Location())
	}
}

func TestQueriesAreNotCompiled(t *testing.T) {
	t.Parallel()
	pool := databasetest.New(t)
	for address, want := range map[string]string{
		pool.Config().ConnString():                                "off",
		withParameter(t, pool.Config().ConnString(), "jit", "on"): "on",
	} {
		opened, err := database.Open(t.Context(), address)
		if err != nil {
			t.Fatal(err)
		}
		defer opened.Close()
		var jit string
		if err := opened.QueryRow(t.Context(), "SHOW jit").Scan(&jit); err != nil {
			t.Fatal(err)
		}
		if jit != want {
			t.Errorf("jit = %q, want %q", jit, want)
		}
	}
}

func withParameter(t *testing.T, address, name, value string) string {
	t.Helper()
	parsed, err := url.Parse(address)
	if err != nil {
		t.Fatal(err)
	}
	query := parsed.Query()
	query.Set(name, value)
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

func TestAnOlderMigrationMayArriveLater(t *testing.T) {
	t.Parallel()
	pool := databasetest.New(t)
	url := pool.Config().ConnString()
	table := func(name string) *fstest.MapFile {
		return &fstest.MapFile{Data: []byte("-- +goose Up\nCREATE TABLE " + name + " (id integer);\n")}
	}
	later := fstest.MapFS{"29990101000200_later.sql": table("later")}
	if err := database.Apply(t.Context(), url, later); err != nil {
		t.Fatal(err)
	}
	both := fstest.MapFS{"29990101000200_later.sql": table("later"), "29990101000100_earlier.sql": table("earlier")}
	if err := database.Apply(t.Context(), url, both); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(t.Context(), "SELECT id FROM earlier"); err != nil {
		t.Fatal(err)
	}
}

func TestADatabaseOfANewerVersionIsRecognised(t *testing.T) {
	t.Parallel()
	pool := databasetest.New(t)
	url := pool.Config().ConnString()
	if err := database.CheckFits(t.Context(), url); err != nil {
		t.Fatalf("CheckFits() = %v for the database of this version", err)
	}
	newer := fstest.MapFS{"29990101000100_newer.sql": {Data: []byte("-- +goose Up\nSELECT 1;\n")}}
	if err := database.Apply(t.Context(), url, newer); err != nil {
		t.Fatal(err)
	}
	if err := database.CheckFits(t.Context(), url); !errors.Is(err, database.ErrNewer) {
		t.Fatalf("CheckFits() = %v, want ErrNewer", err)
	}
}

func TestAnEmptyDatabaseFitsEveryVersion(t *testing.T) {
	t.Parallel()
	pool := databasetest.New(t)
	if _, err := pool.Exec(t.Context(), "DROP TABLE goose_db_version"); err != nil {
		t.Fatal(err)
	}
	if err := database.CheckFits(t.Context(), pool.Config().ConnString()); err != nil {
		t.Fatal(err)
	}
}

func TestMigrateLikeStopsWhereTheOtherDatabaseStopped(t *testing.T) {
	t.Parallel()
	pool := databasetest.New(t)
	all, err := database.AppliedVersions(t.Context(), pool)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(t.Context(), "DROP SCHEMA public CASCADE; CREATE SCHEMA public"); err != nil {
		t.Fatal(err)
	}
	earlier := slices.Delete(slices.Clone(all), 3, 4)[:8]
	if err := database.MigrateLike(t.Context(), pool.Config().ConnConfig, earlier); err != nil {
		t.Fatal(err)
	}
	if applied, err := database.AppliedVersions(t.Context(), pool); err != nil || !slices.Equal(applied, earlier) {
		t.Fatalf("applied %v, %v, want %v", applied, err, earlier)
	}
	if err := database.Migrate(t.Context(), pool.Config().ConnString()); err != nil {
		t.Fatal(err)
	}
	if applied, err := database.AppliedVersions(t.Context(), pool); err != nil || !slices.Equal(applied, all) {
		t.Fatalf("applied %v, %v, want %v", applied, err, all)
	}
}
