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
	apply := func(name, statement string) {
		t.Helper()
		if err := database.Apply(t.Context(), url, fstest.MapFS{name: {Data: []byte("-- +goose Up\n" + statement)}}); err != nil {
			t.Fatal(err)
		}
	}
	apply("29990101000100_harmless.sql", "CREATE TABLE later (id integer);\n")
	if err := errors.Join(database.CheckFits(t.Context(), url), database.Migrate(t.Context(), url)); err != nil {
		t.Fatalf("a migration that only adds stops this version: %v", err)
	}
	apply("29990101000200_breaking.sql", "INSERT INTO breaking_migrations (version) VALUES (29990101000200);\n")
	if err := database.CheckFits(t.Context(), url); !errors.Is(err, database.ErrNewer) {
		t.Fatalf("CheckFits() = %v, want ErrNewer", err)
	}
}

func TestADatabaseWithAnotherHistoryIsRefused(t *testing.T) {
	t.Parallel()
	const joined = 29990101000000
	if err := database.CheckVersions([]int64{joined}, nil); !errors.Is(err, database.ErrNewer) {
		t.Fatalf("CheckVersions() = %v, want ErrNewer for a database that lacks every known migration", err)
	}
}

func TestADatabaseWithoutMarksCountsEveryMigrationAsBreaking(t *testing.T) {
	t.Parallel()
	pool := databasetest.New(t)
	if _, err := pool.Exec(t.Context(), "DROP TABLE breaking_migrations; INSERT INTO goose_db_version (version_id, is_applied) VALUES (29990101000000, true)"); err != nil {
		t.Fatal(err)
	}
	if err := database.CheckFits(t.Context(), pool.Config().ConnString()); !errors.Is(err, database.ErrNewer) {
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

func TestARuleThatIsNamedAfterItsSentenceGetsTheNewWords(t *testing.T) {
	t.Parallel()
	pool := databasetest.New(t)
	all, err := database.AppliedVersions(t.Context(), pool)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(t.Context(), "DROP SCHEMA public CASCADE; CREATE SCHEMA public"); err != nil {
		t.Fatal(err)
	}
	before := all[:slices.Index(all, 20261227000043)]
	if err := database.MigrateLike(t.Context(), pool.Config().ConnConfig, before); err != nil {
		t.Fatal(err)
	}
	for _, rule := range []struct{ kind, name, want string }{
		{"device-off", "When desk goes off, let all agents go on", "When desk turns off, let all agents continue"},
		{"device-on", "When desk goes on, run Report", "When desk turns on, run Report"},
		{"home", "When the show goes on, clap", "When the show goes on, clap"},
		{"device-on", "The morning goes on, slowly", "The morning goes on, slowly"},
	} {
		if _, err := pool.Exec(t.Context(), `INSERT INTO rules (login, name, trigger, actions, most_per_hour, enabled, created_at)
			VALUES ($2, $1, jsonb_build_object('kind', $3::text), '[]', 1, true, now())`, rule.name, rule.want, rule.kind); err != nil {
			t.Fatal(err)
		}
	}
	if err := database.Migrate(t.Context(), pool.Config().ConnString()); err != nil {
		t.Fatal(err)
	}
	var wrong int
	if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM rules WHERE name <> login").Scan(&wrong); err != nil || wrong != 0 {
		t.Fatalf("%d rules have another name than wanted, %v", wrong, err)
	}
}
