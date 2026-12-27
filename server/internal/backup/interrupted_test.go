package backup

import (
	"path/filepath"
	"testing"

	"github.com/jackc/pgx/v5"
)

func (p hubPlace) interruptRestore(t *testing.T) {
	t.Helper()
	staged, err := stageFiles(p.FilesDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = staged.folder.Close() })
	p.write(t, filepath.Join(stagingName, finishedID.String()), "a file on its way back")
	p.makeDatabase(t, newSuffix)
	p.makeDatabase(t, oldSuffix)
}

func (p hubPlace) makeDatabase(t *testing.T, suffix string) {
	t.Helper()
	name := pgx.Identifier{p.pool.Config().ConnConfig.Database + suffix}.Sanitize()
	p.administer(t, "CREATE DATABASE "+name)
	t.Cleanup(func() { p.administer(t, "DROP DATABASE IF EXISTS "+name) })
}

func TestWhatAnInterruptedRestoreLeftIsRemoved(t *testing.T) {
	t.Parallel()
	place := newPlace(t)
	place.addFiles(t)
	place.addNote(t, "still here")
	before, files := place.contents(t), place.files(t)
	place.interruptRestore(t)
	if err := ForgetInterrupted(t.Context(), place.Place); err != nil {
		t.Fatal(err)
	}
	place.wantNoLeftovers(t)
	wantSame(t, place.contents(t), before)
	wantSame(t, place.files(t), files)
}

func TestARestoreThatStillRunsIsLeftAlone(t *testing.T) {
	t.Parallel()
	place := newPlace(t)
	place.interruptRestore(t)
	settings := place.pool.Config().ConnConfig.Copy()
	settings.Database += newSuffix
	running, err := pgx.ConnectConfig(t.Context(), settings)
	if err != nil {
		t.Fatal(err)
	}
	defer running.Close(t.Context())
	if err := ForgetInterrupted(t.Context(), place.Place); err == nil {
		t.Fatal("the database of a restore that still runs was removed")
	}
	if _, there := place.files(t)[stagingName]; !there {
		t.Fatal("the files of a restore that still runs were removed")
	}
	if err := running.Ping(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func TestADatabaseThatNoRestoreLeftIsNotRemoved(t *testing.T) {
	t.Parallel()
	place := newPlace(t)
	place.makeDatabase(t, newSuffix)
	if err := ForgetInterrupted(t.Context(), place.Place); err != nil {
		t.Fatal(err)
	}
	name := place.pool.Config().ConnConfig.Database + newSuffix
	if left := place.list(t, "SELECT datname::text FROM pg_database WHERE datname = $1", name); len(left) != 1 {
		t.Fatal("a database that somebody made by hand was removed")
	}
}
