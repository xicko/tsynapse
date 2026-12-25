package databasetest

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

func TestOldDatabasesGoAndNewOnesStay(t *testing.T) {
	t.Parallel()
	admin, err := pgx.ConnectConfig(t.Context(), New(t).Config().ConnConfig)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = admin.Close(t.Context()) }()
	create := func(age time.Duration) string {
		now := time.Now()
		name := fmt.Sprintf("test_%012x%020x", now.Add(-age).UnixMilli(), now.UnixNano())
		execute(t, admin, "CREATE DATABASE "+name)
		return name
	}
	old, young := create(longestTest+time.Minute), create(longestTest-time.Minute)
	defer execute(t, admin, "DROP DATABASE "+young)

	execute(t, admin, "SELECT pg_advisory_lock($1)", templateLock)
	sweep(t, admin)
	execute(t, admin, "SELECT pg_advisory_unlock($1)", templateLock)

	rows, err := admin.Query(t.Context(), "SELECT datname FROM pg_database WHERE datname = ANY($1)", []string{old, young})
	if err != nil {
		t.Fatal(err)
	}
	left, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{young}; !slices.Equal(left, want) {
		t.Errorf("%v are left, want %v", left, want)
	}
}
