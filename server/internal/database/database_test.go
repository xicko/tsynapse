package database_test

import (
	"testing"
	"time"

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
