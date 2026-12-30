package backup

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestABackupOfTheHubBringsBackEverything(t *testing.T) {
	t.Parallel()
	place := newKeptPlace(t)
	place.fill(t)
	photo := place.addFile(t, "a photo of the sea")
	before := place.hubPlace.contents(t)
	saved := place.keep(t, savedAt, "")
	if saved.Files != 2 || len(saved.Added) != 2 || saved.Size == 0 || saved.Name != "tsynapse-2026-12-22T093000Z.tar" {
		t.Fatalf("saved %+v", saved)
	}

	place.run(t, "TRUNCATE notes, notifications, agent_sessions CASCADE")
	place.removeFile(t, photo)
	place.addNote(t, "after the backup")
	place.leave(t)
	restored, err := place.restore(t, saved.Name, Options{Replace: true})
	if err != nil {
		t.Fatal(err)
	}
	if restored.Files != 2 || restored.Rows != saved.Rows {
		t.Errorf("restored %+v", restored)
	}
	wantSame(t, place.hubPlace.contents(t), before)
	if got := place.content(t, photo); got != "a photo of the sea" {
		t.Errorf("the deleted file is %q", got)
	}
	place.wantNoLeftovers(t)
}

func TestABackupCostsOnlyWhatChanged(t *testing.T) {
	t.Parallel()
	place := newKeptPlace(t)
	large := strings.Repeat("a large video ", 100_000)
	first := place.addFile(t, large)
	place.addFile(t, large)
	place.keep(t, night(0), "")
	place.addFile(t, "one more")
	second := place.keep(t, night(1), "")
	if len(second.Added) != 1 || second.Files != 3 {
		t.Fatalf("the second backup added %q and has %d files", second.Added, second.Files)
	}
	if second.Size > int64(len(large)/2) {
		t.Fatalf("the second backup has %d bytes", second.Size)
	}
	if stored := place.contents(t); len(stored) != 2 {
		t.Fatalf("stored %q", stored)
	}
	live, err := os.Stat(filepath.Join(place.FilesDir, first.String()))
	if err != nil {
		t.Fatal(err)
	}
	kept, err := os.Stat(filepath.Join(HubVault(place.FilesDir), contentName(digestOf([]byte(large)))))
	if err != nil || !os.SameFile(live, kept) {
		t.Fatalf("the content takes room twice, %v", err)
	}
}

func TestTheSizeCountsOnlyContentsThatNobodyElseHas(t *testing.T) {
	t.Parallel()
	place := newKeptPlace(t)
	content := strings.Repeat("a large video ", 100_000)
	file := place.addFile(t, content)
	made := place.keep(t, night(0), "")
	size := func() int64 {
		bytes, err := place.vault.Size(night(0))
		if err != nil {
			t.Fatal(err)
		}
		return bytes
	}
	if got := size(); got != made.Size {
		t.Fatalf("the backups take %d bytes, want %d", got, made.Size)
	}
	if err := os.Remove(filepath.Join(place.FilesDir, file.String())); err != nil {
		t.Fatal(err)
	}
	if got, want := size(), made.Size+int64(len(content)); got != want {
		t.Fatalf("after the file is gone the backups take %d bytes, want %d", got, want)
	}
}

func TestAFolderWithoutHardLinksGetsCopies(t *testing.T) {
	t.Parallel()
	place := newKeptPlace(t)
	place.addFile(t, "a photo")
	elsewhere := openVault(t, filepath.Join(t.TempDir(), "elsewhere"))
	if _, err := elsewhere.Save(t.Context(), place.Place, Request{Version: "test", Now: savedAt}); err != nil {
		t.Fatal(err)
	}
	copied, err := elsewhere.OpenContent(digestOf([]byte("a photo")))
	if err != nil {
		t.Fatal(err)
	}
	defer copied.Close()
	if content, err := io.ReadAll(copied); err != nil || string(content) != "a photo" {
		t.Fatalf("copied %q, %v", content, err)
	}
}

func TestABackupWithoutItsFilesIsRefused(t *testing.T) {
	t.Parallel()
	source, target := newKeptPlace(t), newKeptPlace(t)
	source.addFile(t, "a photo")
	source.addNote(t, "from the backup")
	target.addNote(t, "still here")
	target.leave(t)
	saved := source.keep(t, savedAt, "")
	small, err := os.ReadFile(filepath.Join(HubVault(source.FilesDir), saved.Name))
	if err != nil {
		t.Fatal(err)
	}
	before := target.hubPlace.contents(t)
	target.leave(t)
	var missing *MissingError
	if err := restore(t.Context(), target.hubPlace, small, true); !errors.As(err, &missing) || missing.Count != 1 || !strings.Contains(err.Error(), "file of a photo") {
		t.Fatalf("Restore() = %v, want the name of the missing file", err)
	}
	wantSame(t, target.hubPlace.contents(t), before)
	target.wantNoLeftovers(t)

	target.leave(t)
	restored, err := Restore(t.Context(), target.Place, bytes.NewReader(small), Options{Replace: true, WithoutMissing: true})
	if err != nil || len(restored.Lost) != 1 || restored.Files != 0 {
		t.Fatalf("Restore() without the missing file = %+v, %v", restored, err)
	}
	if notes := target.list(t, "SELECT body FROM notes"); !slices.Equal(notes, []string{"from the backup"}) {
		t.Fatalf("notes = %q", notes)
	}
}

func TestADamagedCopyOfADeletedFileIsNotPutBack(t *testing.T) {
	t.Parallel()
	place := newKeptPlace(t)
	photo := place.addFile(t, "a photo")
	saved := place.keep(t, savedAt, "")
	place.removeFile(t, photo)
	place.damage(t, contentName(digestOf([]byte("a photo"))))
	place.leave(t)
	if _, err := place.restore(t, saved.Name, Options{Replace: true}); !errors.As(err, new(*MissingError)) {
		t.Fatalf("Restore() = %v", err)
	}
	if got := place.content(t, photo); got != "gone" {
		t.Fatalf("the file is %q", got)
	}
}

func TestABackupOfTheFirstFormatIsRestored(t *testing.T) {
	t.Parallel()
	file, err := os.Open("testdata/format-1.tar.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	old, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	target := newEmptyPlace(t)
	restored, err := Restore(t.Context(), target.Place, old, Options{})
	if err != nil || restored.Files != 2 {
		t.Fatalf("Restore() = %+v, %v", restored, err)
	}
	wantSame(t, target.files(t), map[string]string{
		finishedID.String(): "whole content",
		startedID.String():  "half",
		markerName:          "0197c0de-0000-4000-8000-0000000000ff",
	})
	for query, want := range map[string]string{
		"SELECT body FROM notes":                              "from format 1",
		"SELECT body FROM agent_events":                       "one\ntwo",
		"SELECT title FROM notifications":                     "Ünïcode ☕ 日本",
		"SELECT hostname FROM devices WHERE online":           "tab\there \\ and \\N",
		"SELECT token FROM push_tokens":                       "invented-token",
		"SELECT host(addresses[2]) FROM devices WHERE online": "fd7a:115c:a1e0::7",
		"SELECT wake_enabled::text FROM settings":             "false",
		"SELECT encode(sha256, 'hex') FROM files LIMIT 1":     strings.Repeat("ab", 32),
	} {
		if got := target.list(t, query); !slices.Equal(got, []string{want}) {
			t.Errorf("%s = %q, want %q", query, got, want)
		}
	}
}

func TestAnUploadThatGoesOnAfterARestoreDamagesNoBackup(t *testing.T) {
	t.Parallel()
	place := newKeptPlace(t)
	const whole = "half and the rest"
	place.run(t, "INSERT INTO files (id, device_id, name, size_bytes, received_bytes) VALUES ($1, 'nPHONE1CNTRL', 'a.bin', $2, 4)", startedID, len(whole))
	place.write(t, startedID.String(), "half")
	early := place.keep(t, night(0), BeforeUpdate)
	place.write(t, startedID.String(), whole)
	place.run(t, "UPDATE files SET received_bytes = size_bytes, completed_at = now(), sha256 = decode($1, 'hex')", digestOf([]byte(whole)))
	late := place.keep(t, night(1), "")
	if len(late.Added) != 1 {
		t.Fatalf("added %q", late.Added)
	}

	place.leave(t)
	if _, err := place.restore(t, early.Name, Options{Replace: true}); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(filepath.Join(place.FilesDir, startedID.String()), 4); err != nil {
		t.Fatal(err)
	}
	place.leave(t)
	if _, err := place.restore(t, late.Name, Options{Replace: true}); err != nil {
		t.Fatal(err)
	}
	if got := place.content(t, startedID); got != whole {
		t.Fatalf("the file is %q", got)
	}
}

func TestADamagedFileIsSetAsideAndNotSavedAgain(t *testing.T) {
	t.Parallel()
	place := newKeptPlace(t)
	place.addFile(t, "a photo")
	place.addFile(t, "a letter")
	place.keep(t, night(0), "")
	photo := digestOf([]byte("a photo"))
	place.damage(t, contentName(photo))
	damaged, err := place.vault.ExamineContents(t.Context(), always)
	if err != nil || !slices.Equal(damaged, []string{photo}) {
		t.Fatalf("ExamineContents() = %q, %v", damaged, err)
	}
	if saved := place.keep(t, night(1), ""); saved.Files != 1 || len(saved.Lost) != 1 {
		t.Fatalf("saved %+v", saved)
	}
	place.tidy(t, 7, night(1))
	place.addFile(t, "a photo")
	if saved := place.keep(t, night(2), ""); saved.Files != 2 || len(saved.Lost) != 1 || !slices.Equal(saved.Added, []string{photo}) {
		t.Fatalf("saved %+v after the same photo was sent again", saved)
	}
}

func changeTheLargestPart(content []byte) {
	source := bytes.NewReader(content)
	archive := tar.NewReader(source)
	largest, middle := int64(0), 0
	for header, err := archive.Next(); err == nil; header, err = archive.Next() {
		if header.Size > largest {
			largest, middle = header.Size, len(content)-source.Len()+int(header.Size/2)
		}
	}
	content[middle] ^= 0x20
}

func TestADamagedBackupDoesNotCountAnyMore(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(content []byte){
		"a table is changed":    changeTheLargestPart,
		"the beginning is gone": func(content []byte) { clear(content[:512]) },
		"nothing is left":       func(content []byte) { clear(content) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			place := newKeptPlace(t)
			place.addNote(t, strings.Repeat("a note ", 1000))
			first, second := place.keep(t, night(0), ""), place.keep(t, night(1), "")
			place.harm(t, second.Name, change)
			damaged, err := place.vault.ExamineBackups(t.Context(), night(1), always)
			if err != nil || !slices.Equal(damaged, []string{second.Name}) {
				t.Fatalf("ExamineBackups() = %q, %v", damaged, err)
			}
			place.wantNames(t, night(1), first.Name)
			third, fourth := place.keep(t, night(2), ""), place.keep(t, night(3), "")
			place.tidy(t, 2, night(3))
			place.wantNames(t, night(3), fourth.Name, third.Name)
			if left, err := filepath.Glob(filepath.Join(HubVault(place.FilesDir), "*"+damagedSuffix)); err != nil || len(left) > 0 {
				t.Fatalf("left behind: %q, %v", left, err)
			}
		})
	}
}

func TestACheckThatIsCancelledFindsNoDamage(t *testing.T) {
	t.Parallel()
	place := newKeptPlace(t)
	kept := place.keep(t, night(0), "")
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	if damaged, err := place.vault.ExamineBackups(cancelled, night(0), always); !errors.Is(err, context.Canceled) || len(damaged) > 0 {
		t.Fatalf("ExamineBackups() = %q, %v", damaged, err)
	}
	place.wantNames(t, night(0), kept.Name)
}

func TestATrialLoadsTheTablesAndLeavesNothing(t *testing.T) {
	t.Parallel()
	place := newKeptPlace(t)
	place.fill(t)
	saved := place.keep(t, savedAt, "")
	if err := place.vault.Try(t.Context(), place.Place, saved.Name); err != nil {
		t.Fatal(err)
	}
	place.vault.measure = fakeDisk{free: func() int64 { return reservedBytes }}.measure
	if err := place.vault.Try(t.Context(), place.Place, saved.Name); !errors.As(err, new(*NoRoomError)) {
		t.Fatalf("Try() on a full disk = %v", err)
	}
	name := place.pool.Config().ConnConfig.Database + trialSuffix
	if left := place.list(t, "SELECT datname::text FROM pg_database WHERE datname = $1", name); len(left) > 0 {
		t.Fatalf("left behind: %q", left)
	}
	place.administer(t, `CREATE DATABASE "`+name+`"`)
	if err := ForgetTrial(t.Context(), place.Place); err != nil {
		t.Fatal(err)
	}
	if left := place.list(t, "SELECT datname::text FROM pg_database WHERE datname = $1", name); len(left) > 0 {
		t.Fatalf("a trial that was killed left %q", left)
	}
}

func TestOnlyNamesOfBackupsAreOpened(t *testing.T) {
	t.Parallel()
	vault := openVault(t, filepath.Join(t.TempDir(), "vault"))
	for _, name := range []string{"", ".lock", "../elsewhere", "tsynapse-2026-12-22T093000Z.tar", "tsynapse-2026-12-22T093000Z.tar.part", "contents"} {
		if _, err := vault.Open(name); !errors.Is(err, ErrUnknown) {
			t.Errorf("Open(%q) = %v", name, err)
		}
	}
	for _, checksum := range []string{"", "..", strings.Repeat("a", 64), strings.Repeat("A", 64), "../" + strings.Repeat("a", 64)} {
		if _, err := vault.OpenContent(checksum); !errors.Is(err, ErrUnknown) {
			t.Errorf("OpenContent(%q) = %v", checksum, err)
		}
	}
	if _, err := vault.Save(t.Context(), Place{}, Request{Reason: "../up", Now: time.Now()}); err == nil {
		t.Error("a reason with a path was taken")
	}
}

func TestOtherAccountsReadNoBackupAndNoCopyOfOne(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("Windows takes these rights from the folder of the user")
	}
	place := newKeptPlace(t)
	place.addFile(t, "a photo")
	saved := place.keep(t, savedAt, "")
	copied := filepath.Join(t.TempDir(), "copies")
	if err := copyOf(t, openVault(t, copied), &vaultSource{vault: place.vault}, saved.Kept); err != nil {
		t.Fatal(err)
	}
	for _, folder := range []string{HubVault(place.FilesDir), copied} {
		files := 0
		if err := filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			details, err := entry.Info()
			if err != nil {
				return err
			}
			if details.Mode().Perm()&0o077 != 0 {
				t.Errorf("%s has the rights %v", entry.Name(), details.Mode())
			}
			if !entry.IsDir() {
				files++
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		if files < 2 {
			t.Errorf("%s holds %d files", folder, files)
		}
	}
}
