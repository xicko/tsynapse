package backup

import (
	"archive/tar"
	"bytes"
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/backup/store"
	"github.com/xicko/tsynapse/server/internal/database"
)

func TestABackupRestoresIntoAnEmptyDatabase(t *testing.T) {
	t.Parallel()
	source, target := newPlace(t), newEmptyPlace(t)
	source.fill(t)
	var output bytes.Buffer
	saved, err := Save(t.Context(), source.Place, &output, "1.2.3", savedAt)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := Restore(t.Context(), target.Place, &output, Options{})
	if err != nil {
		t.Fatal(err)
	}
	wantSame(t, target.contents(t), source.contents(t))
	wantSame(t, target.files(t), map[string]string{
		finishedID.String(): "whole content",
		startedID.String():  "half",
		markerName:          source.storeID(t),
	})
	target.wantNoLeftovers(t)
	if restored.Version != "1.2.3" || !restored.CreatedAt.Equal(savedAt) || restored.Rows != saved.Rows || restored.Files != 2 {
		t.Errorf("restored %+v, saved %+v", restored, saved)
	}
}

type hookedWriter struct {
	output io.Writer
	hook   func()
}

func (w *hookedWriter) Write(content []byte) (int, error) {
	if w.hook != nil {
		w.hook()
		w.hook = nil
	}
	return w.output.Write(content)
}

func TestABackupIsOneMomentOfAHubThatRuns(t *testing.T) {
	t.Parallel()
	source, target := newPlace(t), newEmptyPlace(t)
	source.fill(t)
	want := source.contents(t)
	var saved bytes.Buffer
	output := &hookedWriter{output: &saved, hook: func() { source.addNote(t, "written while the backup runs") }}
	if _, err := Save(t.Context(), source.Place, output, "1.2.3", savedAt); err != nil {
		t.Fatal(err)
	}
	if err := restore(t.Context(), target, saved.Bytes(), false); err != nil {
		t.Fatal(err)
	}
	wantSame(t, target.contents(t), want)
}

func TestABackupCoversEverySequence(t *testing.T) {
	t.Parallel()
	place := newPlace(t)
	if sequences := place.list(t, "SELECT sequencename::text FROM pg_sequences WHERE schemaname = 'public' AND sequencename NOT LIKE 'goose%'"); len(sequences) > 0 {
		t.Fatalf("a backup does not save the position of %v, so a restored hub would give out the same numbers again", sequences)
	}
}

func TestALargeTableIsCutBetweenRows(t *testing.T) {
	t.Parallel()
	source := newPlace(t)
	source.fill(t)
	parts := 0
	archive := tar.NewReader(bytes.NewReader(source.save(t)))
	for {
		header, err := archive.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		content, err := io.ReadAll(archive)
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(header.Name, databasePart) {
			if table := unpack(t, content); !bytes.HasSuffix(table, []byte("\n")) {
				t.Errorf("%s ends inside a row", header.Name)
			}
		}
		if strings.HasPrefix(header.Name, databasePart+"agent_events/") {
			parts++
		}
	}
	if parts < 2 {
		t.Fatalf("the events are in %d parts, the test needs several", parts)
	}
}

func TestAFileThatIsGoneIsNamedAndDoesNotStopTheBackup(t *testing.T) {
	t.Parallel()
	source, target := newPlace(t), newEmptyPlace(t)
	source.addFiles(t)
	source.write(t, startedID.String(), "hal")
	var output bytes.Buffer
	saved, err := Save(t.Context(), source.Place, &output, "test", savedAt)
	if err != nil {
		t.Fatal(err)
	}
	if len(saved.Lost) != 1 || saved.Lost[0] != startedID || saved.Files != 1 {
		t.Fatalf("saved %+v, want %s lost", saved, startedID)
	}
	if err := restore(t.Context(), target, output.Bytes(), false); err != nil {
		t.Fatal(err)
	}
	if _, there := target.files(t)[startedID.String()]; there {
		t.Fatal("a file came back that the backup does not have")
	}
}

func TestAFilesFolderOfAnotherDatabaseIsNotSaved(t *testing.T) {
	t.Parallel()
	source := newPlace(t)
	source.addFiles(t)
	source.write(t, markerName, "0197c0de-0000-4000-8000-000000000000")
	_, err := Save(t.Context(), source.Place, io.Discard, "test", savedAt)
	if err == nil || !strings.Contains(err.Error(), "is its disk mounted?") {
		t.Fatalf("Save() = %v, want a warning about the disk", err)
	}
}

func TestAHubWithoutFilesNeedsNoFilesFolder(t *testing.T) {
	t.Parallel()
	source := newPlace(t)
	source.FilesDir += "/never-made"
	if saved, err := Save(t.Context(), source.Place, io.Discard, "test", savedAt); err != nil || saved.Files != 0 {
		t.Fatalf("Save() = %+v, %v", saved, err)
	}
}

func TestAnEmptyDatabaseIsNotSaved(t *testing.T) {
	t.Parallel()
	if _, err := Save(t.Context(), newEmptyPlace(t).Place, io.Discard, "test", savedAt); err == nil {
		t.Fatal("a backup without anything in it counts as a backup")
	}
}

func TestABrokenBackupChangesNothing(t *testing.T) {
	t.Parallel()
	source, target := newPlace(t), newPlace(t)
	source.addFiles(t)
	source.addNote(t, "from the backup")
	target.addFiles(t)
	target.write(t, finishedID.String(), "13 other byte")
	target.addNote(t, "still here")
	before, files := target.contents(t), target.files(t)
	saved := source.save(t)

	broken := map[string][]byte{
		"nothing":             {},
		"another file":        []byte(strings.Repeat("not a backup ", 100)),
		"a changed file":      bytes.Replace(saved, []byte("whole content"), []byte("whale content"), 1),
		"a changed table":     flipped(t, saved, "database/notes/1"),
		"a way out":           withEntry(t, saved, "files/../../escaped"),
		"an unknown table":    withEntry(t, saved, "database/pg_authid/1"),
		"an unknown part":     withEntry(t, saved, "settings/hub.env"),
		"without its end":     saved[:len(saved)-3<<10],
		"cut inside a header": saved[:700],
	}
	for size := 1 << 10; size < len(saved)-4<<10; size += 3 << 10 {
		broken["cut after "+string(rune('A'+size/(3<<10)))] = saved[:size]
	}
	for name, content := range broken {
		t.Run(name, func(t *testing.T) {
			target.leave(t)
			if bytes.Equal(content, saved) {
				t.Fatal("the backup is not broken")
			}
			if err := restore(t.Context(), target, content, true); err == nil {
				t.Fatal("a broken backup was restored")
			}
			wantSame(t, target.contents(t), before)
			wantSame(t, target.files(t), files)
			target.wantNoLeftovers(t)
		})
	}
}

func TestOnlyAnExplicitRestoreReplacesAHub(t *testing.T) {
	t.Parallel()
	source, target := newPlace(t), newPlace(t)
	source.fill(t)
	target.addNote(t, "newer")
	target.leave(t)
	saved := source.save(t)
	if err := restore(t.Context(), target, saved, false); !errors.Is(err, ErrHasTables) {
		t.Fatalf("Restore() = %v, want ErrHasTables", err)
	}
	if err := restore(t.Context(), target, saved, true); err != nil {
		t.Fatal(err)
	}
	wantSame(t, target.contents(t), source.contents(t))
	target.wantNoLeftovers(t)
}

func TestARunningHubIsNotReplaced(t *testing.T) {
	t.Parallel()
	source, target := newPlace(t), newPlace(t)
	target.addNote(t, "still here")
	saved := source.save(t)
	if err := restore(t.Context(), target, saved, true); !errors.Is(err, ErrInUse) {
		t.Fatalf("Restore() = %v, want ErrInUse", err)
	}

	target.leave(t)
	startsMeanwhile := &hookedReader{input: bytes.NewReader(saved), hook: func() { target.run(t, "SELECT 1") }}
	if _, err := Restore(t.Context(), target.Place, startsMeanwhile, Options{Replace: true}); !errors.Is(err, ErrInUse) {
		t.Fatalf("Restore() = %v, want ErrInUse for a hub that started meanwhile", err)
	}
	if notes := target.list(t, "SELECT body FROM notes"); !slices.Equal(notes, []string{"still here"}) {
		t.Fatalf("notes = %v", notes)
	}
	target.wantNoLeftovers(t)
}

func TestACancelledRestoreLeavesNothingBehind(t *testing.T) {
	t.Parallel()
	source, target := newPlace(t), newEmptyPlace(t)
	source.fill(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	cancelled := &hookedReader{input: bytes.NewReader(source.save(t)), hook: cancel}
	if _, err := Restore(ctx, target.Place, cancelled, Options{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("Restore() = %v, want context.Canceled", err)
	}
	if tables := target.list(t, "SELECT tablename::text FROM pg_tables WHERE schemaname = 'public'"); len(tables) > 0 {
		t.Fatalf("tables = %v, want none", tables)
	}
	target.wantNoLeftovers(t)
}

func TestABackupOfAnOlderVersionIsBroughtUpToDate(t *testing.T) {
	t.Parallel()
	source, target := newPlace(t), newEmptyPlace(t)
	all, err := database.AppliedVersions(t.Context(), source.pool)
	if err != nil {
		t.Fatal(err)
	}
	source.run(t, "DROP SCHEMA public CASCADE")
	source.run(t, "CREATE SCHEMA public")
	if err := database.MigrateLike(t.Context(), source.pool.Config().ConnConfig, all[:len(all)-1]); err != nil {
		t.Fatal(err)
	}
	source.addFiles(t)
	if err := restore(t.Context(), target, source.save(t), false); err != nil {
		t.Fatal(err)
	}
	applied, err := database.AppliedVersions(t.Context(), target.pool)
	if err != nil || !slices.Equal(applied, all) {
		t.Fatalf("applied = %v, %v, want %v", applied, err, all)
	}
	if names := target.list(t, "SELECT name FROM files ORDER BY id"); !slices.Equal(names, []string{"a photo.jpg", "half.bin"}) {
		t.Fatalf("files = %v", names)
	}
}

func TestABackupOfAHubThatGotAMigrationLateIsRestored(t *testing.T) {
	t.Parallel()
	source, target := newPlace(t), newEmptyPlace(t)
	all, err := database.AppliedVersions(t.Context(), source.pool)
	if err != nil {
		t.Fatal(err)
	}
	const late, firstThatNeedsIt = 20261222000022, 20261223000011
	if !slices.Contains(all, late) || !slices.Contains(all, firstThatNeedsIt) {
		t.Fatalf("the test needs the migrations %d and %d", late, firstThatNeedsIt)
	}
	source.run(t, "DROP SCHEMA public CASCADE")
	source.run(t, "CREATE SCHEMA public")
	settings := source.pool.Config().ConnConfig
	before := slices.DeleteFunc(slices.Clone(all), func(version int64) bool { return version == late || version >= firstThatNeedsIt })
	if err := errors.Join(database.MigrateLike(t.Context(), settings, before), database.MigrateFully(t.Context(), settings)); err != nil {
		t.Fatal(err)
	}
	source.fill(t)
	source.run(t, "UPDATE files SET keep_seconds = 3600, idempotency_key = 'invented-key-' || size_bytes")
	if err := restore(t.Context(), target, source.save(t), false); err != nil {
		t.Fatal(err)
	}
	const kept = "SELECT concat_ws(' ', id, name, size_bytes, received_bytes, keep_seconds, idempotency_key) FROM files ORDER BY id"
	if got, want := target.list(t, kept), source.list(t, kept); !slices.Equal(got, want) || !strings.HasSuffix(got[0], " 3600 invented-key-13") {
		t.Fatalf("files = %q, want %q", got, want)
	}
	wantSame(t, target.files(t), source.confirmedFiles(t))
}

func TestARestoreThatFailsAtTheEndDamagesNoFile(t *testing.T) {
	t.Parallel()
	place := newPlace(t)
	place.addFiles(t)
	saved := place.save(t)
	whole := "half" + strings.Repeat(" and the rest", 8)
	place.write(t, startedID.String(), whole)
	place.leave(t)
	inTheWay := pgx.Identifier{place.pool.Config().ConnConfig.Database + oldSuffix}.Sanitize()
	blocked := &hookedReader{input: bytes.NewReader(saved), hook: func() { place.administer(t, "CREATE DATABASE "+inTheWay) }}
	if _, err := Restore(t.Context(), place.Place, blocked, Options{Replace: true}); err == nil || !strings.Contains(err.Error(), "put the new database in place") {
		t.Fatalf("Restore() = %v, want a failure at the end", err)
	}
	place.administer(t, "DROP DATABASE "+inTheWay)
	if got := place.files(t)[startedID.String()]; got != whole {
		t.Fatalf("the file of the hub is now %q", got)
	}
	place.wantNoLeftovers(t)
}

func TestARestoreRepairsDamagedFiles(t *testing.T) {
	t.Parallel()
	place := newPlace(t)
	place.addFiles(t)
	saved := place.save(t)
	for name, damaged := range map[string]string{"changed": "whale content", "too short": "whole", "empty": ""} {
		place.write(t, finishedID.String(), damaged)
		place.leave(t)
		if err := restore(t.Context(), place, saved, true); err != nil {
			t.Fatal(err)
		}
		if got := place.files(t)[finishedID.String()]; got != "whole content" {
			t.Errorf("a file that was %s is %q after the restore", name, got)
		}
	}
}

func TestLongFilesAreComparedToTheirEnd(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("0123456789", compareSize/4)
	for name, test := range map[string]struct {
		content, start string
		want           bool
	}{
		"the same":              {long, long, true},
		"longer":                {long + "more", long, true},
		"nothing saved":         {long, "", true},
		"shorter":               {long[:len(long)-1], long, false},
		"another last byte":     {long[:len(long)-1] + "x", long, false},
		"nothing there":         {"", long, false},
		"ends at a full buffer": {long[:compareSize], long[:compareSize], true},
	} {
		if got, err := startsWith(strings.NewReader(test.content), strings.NewReader(test.start)); err != nil || got != test.want {
			t.Errorf("%s: startsWith() = %v, %v", name, got, err)
		}
	}
}

func TestABackupOfANewerVersionIsRefused(t *testing.T) {
	t.Parallel()
	target := newEmptyPlace(t)
	later := []int64{29990101000000}
	for name, described := range map[string]manifest{
		"a migration that breaks this version": {Format: formatVersion, Migrations: later, Breaking: later},
		"another format":                       {Format: formatVersion + 1},
	} {
		described.Version, described.FileStoreID = "2999-01-01-later", finishedID.String()
		var output bytes.Buffer
		archive, err := newArchiveWriter(&output, described)
		if err != nil {
			t.Fatal(err)
		}
		if err := archive.finish(); err != nil {
			t.Fatal(err)
		}
		err = restore(t.Context(), target, output.Bytes(), false)
		if !errors.Is(err, ErrTooNew) || !strings.Contains(err.Error(), described.Version) {
			t.Errorf("%s: Restore() = %v, want ErrTooNew with the version", name, err)
		}
	}
	target.wantNoLeftovers(t)
}

func TestTablesAreRestoredAfterThoseTheyReferTo(t *testing.T) {
	t.Parallel()
	tables := []table{{Name: "events"}, {Name: "sessions"}, {Name: "users"}}
	references := []store.ListReferencesRow{{Source: "events", Target: "sessions"}, {Source: "sessions", Target: "users"}}
	ordered, err := referredFirst(tables, references)
	if err != nil || ordered[0].Name != "users" || ordered[1].Name != "sessions" || ordered[2].Name != "events" {
		t.Fatalf("referredFirst() = %v, %v", ordered, err)
	}
	circle := slices.Concat(references, []store.ListReferencesRow{{Source: "users", Target: "events"}})
	if _, err := referredFirst(tables, circle); err == nil {
		t.Fatal("a circle has no order")
	}
}

const sizeOfTheRows = 8 << 10

type hookedReader struct {
	input *bytes.Reader
	hook  func()
}

func (r *hookedReader) Read(target []byte) (int, error) {
	if r.hook != nil && r.input.Len() < sizeOfTheRows {
		r.hook()
		r.hook = nil
	}
	return r.input.Read(target)
}

func withEntry(t *testing.T, saved []byte, name string) []byte {
	t.Helper()
	return rewritten(t, saved, func(copied *archiveWriter, entry string, content []byte) error {
		if entry == checksumsName {
			return copied.add(name, 4, strings.NewReader("evil"))
		}
		return copied.addBytes(entry, content)
	})
}

func withoutEntry(t *testing.T, saved []byte, name string) []byte {
	t.Helper()
	return rewritten(t, saved, func(copied *archiveWriter, entry string, content []byte) error {
		if entry == name {
			copied.checksums[name] = digestOf(content)
			return nil
		}
		if entry == checksumsName {
			return nil
		}
		return copied.addBytes(entry, content)
	})
}

func rewritten(t *testing.T, saved []byte, write func(copied *archiveWriter, entry string, content []byte) error) []byte {
	t.Helper()
	archive, described, err := openArchive(bytes.NewReader(saved))
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	copied, err := newArchiveWriter(&output, described)
	if err != nil {
		t.Fatal(err)
	}
	for {
		entry, content, err := archive.next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		held, err := io.ReadAll(content)
		if err != nil {
			t.Fatal(err)
		}
		if err := write(copied, entry, held); err != nil {
			t.Fatal(err)
		}
	}
	if err := errors.Join(write(copied, checksumsName, nil), copied.finish()); err != nil {
		t.Fatal(err)
	}
	return output.Bytes()
}
