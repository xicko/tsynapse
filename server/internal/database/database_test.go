package database_test

import (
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
