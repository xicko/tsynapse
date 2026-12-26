package databasetest

import (
	"cmp"
	"os"
	"slices"
	"testing"
)

func TestOnlyAbandonedDatabasesGo(t *testing.T) {
	t.Parallel()
	own := New(t).Config().ConnConfig.Database
	address := cmp.Or(os.Getenv("TSYN_TEST_DATABASE_URL"), defaultURL)
	admin, owner := connect(t, address), connect(t, address)
	defer func() { _ = admin.Close(t.Context()) }()
	abandoned, used := own+"_abandoned", own+"_used"
	for _, name := range []string{abandoned, used} {
		execute(t, owner, "SELECT pg_advisory_lock($1, hashtext($2))", ownerLock, name)
		execute(t, owner, "CREATE DATABASE "+name)
	}
	left := func() []string {
		return namesFrom(t, admin, "SELECT datname FROM pg_database WHERE datname LIKE $1 ORDER BY datname", own+"%")
	}

	execute(t, owner, "SELECT pg_advisory_unlock($1, hashtext($2))", ownerLock, abandoned)
	removeAbandoned(t, admin)
	if got, want := left(), []string{own, used}; !slices.Equal(got, want) {
		t.Errorf("%v are left, want %v", got, want)
	}

	if err := owner.Close(t.Context()); err != nil {
		t.Fatal(err)
	}
	execute(t, admin, "SELECT pg_advisory_lock($1, hashtext($2))", ownerLock, used)
	execute(t, admin, "SELECT pg_advisory_unlock($1, hashtext($2))", ownerLock, used)
	removeAbandoned(t, admin)
	if got, want := left(), []string{own}; !slices.Equal(got, want) {
		t.Errorf("%v are left after the owner is gone, want %v", got, want)
	}
}
