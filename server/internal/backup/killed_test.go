package backup

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/until"
)

const (
	victimDatabase = "TSYN_TEST_VICTIM_DATABASE"
	victimFiles    = "TSYN_TEST_VICTIM_FILES"
)

func TestVictim(t *testing.T) {
	place := Place{DatabaseURL: os.Getenv(victimDatabase), FilesDir: os.Getenv(victimFiles)}
	if place.DatabaseURL == "" {
		t.Skip("only runs as a process that another test kills")
	}
	vault := openVault(t, HubVault(place.FilesDir))
	connection, err := pgx.Connect(t.Context(), place.DatabaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close(t.Context())
	kept, err := vault.List(night(100_000))
	if err != nil {
		t.Fatal(err)
	}
	from := savedAt
	if len(kept) > 0 {
		from = kept[0].CreatedAt
	}
	for number := 1; ; number++ {
		at := from.Add(time.Duration(number) * 24 * time.Hour)
		change(t.Context(), t, connection, place.FilesDir, at)
		if _, err := vault.Save(t.Context(), place, Request{Version: "test", Now: at}); err != nil {
			t.Fatal(err)
		}
		if err := vault.Tidy(t.Context(), 2, "", at); err != nil {
			t.Fatal(err)
		}
	}
}

func change(ctx context.Context, t *testing.T, connection *pgx.Conn, filesDir string, at time.Time) {
	t.Helper()
	files, err := os.OpenRoot(filesDir)
	if err != nil {
		t.Fatal(err)
	}
	defer files.Close()
	var old uuid.UUID
	if err := connection.QueryRow(ctx, "DELETE FROM files WHERE id = (SELECT id FROM files ORDER BY id LIMIT 1) RETURNING id").Scan(&old); err == nil {
		if err := files.Remove(old.String()); err != nil {
			t.Fatal(err)
		}
	}
	content := strings.Repeat(at.String(), 5000)
	id := uuid.Must(uuid.NewV7())
	if err := files.WriteFile(id.String(), []byte(content), entryMode); err != nil {
		t.Fatal(err)
	}
	if _, err := connection.Exec(ctx, "INSERT INTO files (id, device_id, name, size_bytes, received_bytes, sha256, completed_at) VALUES ($1, 'n', $2, $3, $3, decode($4, 'hex'), now())",
		id, at.String(), len(content), digestOf([]byte(content))); err != nil {
		t.Fatal(err)
	}
}

func TestAProcessThatDiesAtAnyMomentLeavesGoodBackups(t *testing.T) {
	t.Parallel()
	place := newKeptPlace(t)
	place.addNote(t, strings.Repeat("a note ", 1000))
	for number := range 4 {
		place.addFile(t, fmt.Sprintf("file %d", number))
	}
	place.keep(t, savedAt, "")
	for attempt := range 8 {
		victim := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestVictim$")
		victim.Env = append(os.Environ(), victimDatabase+"="+place.DatabaseURL, victimFiles+"="+place.FilesDir)
		if err := victim.Start(); err != nil {
			t.Fatal(err)
		}
		before := place.names(t, night(100_000))[0]
		for deadline := time.Now().Add(until.Patience()); place.names(t, night(100_000))[0] == before; time.Sleep(time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatal("the process makes no backup")
			}
		}
		time.Sleep(time.Duration(attempt*attempt) * 3 * time.Millisecond)
		if err := victim.Process.Kill(); err != nil {
			t.Fatal(err)
		}
		_ = victim.Wait()
		place.wantEveryBackupWhole(t)
	}
	newest := place.names(t, night(100_000))[0]
	at, _ := describeName(newest)
	last := place.keep(t, at.CreatedAt.Add(24*time.Hour), "")
	before := place.hubPlace.contents(t)
	place.leave(t)
	if _, err := place.restore(t, last.Name, Options{Replace: true}); err != nil {
		t.Fatal(err)
	}
	wantSame(t, place.hubPlace.contents(t), before)
}

func (p keptPlace) wantEveryBackupWhole(t *testing.T) {
	t.Helper()
	names := p.names(t, night(100_000))
	if len(names) < 2 {
		t.Fatalf("only %q is left", names)
	}
	for _, name := range names {
		if missing, err := p.vault.examine(t.Context(), name); err != nil || len(missing) > 0 {
			t.Fatalf("%s lacks %d files, %v", name, len(missing), err)
		}
	}
	if damaged, err := p.vault.ExamineContents(t.Context(), always); err != nil || len(damaged) > 0 {
		t.Fatalf("damaged %q, %v", damaged, err)
	}
}

func TestAListNeverMissesABackupThatReplacesAnother(t *testing.T) {
	t.Parallel()
	directory := t.TempDir()
	vault := openVault(t, directory)
	put := func(number int) error {
		return os.WriteFile(filepath.Join(directory, nameOf(night(number), "")), nil, entryMode)
	}
	if err := put(0); err != nil {
		t.Fatal(err)
	}
	replaced := make(chan error, 1)
	go func() {
		var err error
		for number := 0; number < 400 && err == nil; number++ {
			err = errors.Join(put(number+1), os.Remove(filepath.Join(directory, nameOf(night(number), ""))))
			<-time.After(500 * time.Microsecond)
		}
		replaced <- err
	}()
	missed := 0
	for {
		kept, err := vault.List(night(0))
		if err != nil {
			t.Error(err)
		}
		if len(kept) == 0 {
			missed++
		}
		select {
		case err := <-replaced:
			if err != nil || missed > 0 {
				t.Fatalf("%d lists were empty, %v", missed, err)
			}
			return
		default:
		}
	}
}
