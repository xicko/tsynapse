package database

import (
	"io/fs"
	"testing"
	"time"
)

func TestNoMigrationIsFromTheFuture(t *testing.T) {
	t.Parallel()
	migrations, err := Migrations()
	if err != nil {
		t.Fatal(err)
	}
	names, err := fs.Glob(migrations, "*.sql")
	if err != nil || len(names) == 0 {
		t.Fatalf("found %d migrations, %v", len(names), err)
	}
	now := time.Now().UTC().Format("20060102150405")
	if newest := names[len(names)-1]; newest[:len(now)] > now {
		t.Errorf("%s is from the future, in UTC it is %s. A new database would run what somebody writes in the next hours before it", newest, now)
	}
}
