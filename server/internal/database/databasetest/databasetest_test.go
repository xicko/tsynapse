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
	abandoned, used := newName(), newName()
	restored := own + "_trial"
	all := []string{own, restored, abandoned, abandoned + "_trial", used, used + "_trial"}
	for _, name := range []string{abandoned, used} {
		execute(t, owner, "SELECT pg_advisory_lock($1, hashtext($2))", ownerLock, name)
	}
	for _, name := range all[1:] {
		execute(t, owner, "CREATE DATABASE "+name)
	}
	defer execute(t, admin, "DROP DATABASE IF EXISTS "+restored)
	left := func() []string {
		there := namesFrom(t, admin, "SELECT datname FROM pg_database WHERE datname = ANY($1)", all)
		return slices.DeleteFunc(slices.Clone(all), func(name string) bool { return !slices.Contains(there, name) })
	}
	removeOnceFree := func(name string) {
		execute(t, admin, "SELECT pg_advisory_lock($1, hashtext($2))", ownerLock, name)
		defer execute(t, admin, "SELECT pg_advisory_unlock($1, hashtext($2))", ownerLock, name)
		removeAbandoned(t, admin)
	}

	execute(t, owner, "SELECT pg_advisory_unlock($1, hashtext($2))", ownerLock, abandoned)
	removeOnceFree(abandoned)
	if got, want := left(), []string{own, restored, used, used + "_trial"}; !slices.Equal(got, want) {
		t.Errorf("%v are left, want %v", got, want)
	}

	if err := owner.Close(t.Context()); err != nil {
		t.Fatal(err)
	}
	removeOnceFree(used)
	if got, want := left(), []string{own, restored}; !slices.Equal(got, want) {
		t.Errorf("%v are left after the owner is gone, want %v", got, want)
	}
}
