package backups

import (
	"context"
	"crypto/sha256"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
)

func TestAHubSavesItsDataEveryNightWithoutASetting(t *testing.T) {
	t.Parallel()
	hub := newHarness(t)
	if state := hub.state(t); !state.Enabled || state.Last != nil || state.Stored != 0 || state.Kept != 7 || state.Hour != 4 {
		t.Fatalf("a new hub has %+v", state)
	}
	hub.look(t)
	first := hub.state(t)
	if first.Last == nil || first.Stored != 1 || !first.Last.CreatedAt.Equal(hub.now) || first.Last.SizeBytes == 0 || first.Problem != nil || first.Running {
		t.Fatalf("after the first start %+v", first)
	}
	if want := time.Date(2026, 12, 23, 4, 0, 0, 0, time.UTC); first.NextAt == nil || !first.NextAt.Equal(want) {
		t.Fatalf("the next one is at %v, want %v", first.NextAt, want)
	}
	hub.passes(18 * time.Hour)
	hub.look(t)
	if again := hub.state(t); again.Last.Name != first.Last.Name {
		t.Fatal("a second backup was made on the same day")
	}
	hub.passes(31 * time.Minute)
	hub.look(t)
	if next := hub.state(t); next.Last.Name == first.Last.Name || next.Stored != 2 || !next.Last.CreatedAt.Equal(hub.now) {
		t.Fatalf("no backup was made at night: %+v", next.Last)
	}
	if published := hub.Events.Published(); !slices.Contains(published, events.BackupsUpdated) {
		t.Fatalf("published %v", published)
	}
}

func TestAMissedNightIsMadeUpFor(t *testing.T) {
	t.Parallel()
	hub := newHarness(t)
	hub.look(t)
	hub.passes(9 * 24 * time.Hour)
	hub.look(t)
	if state := hub.state(t); !state.Last.CreatedAt.Equal(hub.now) || hub.backupFinding(t).Level != 0 {
		t.Fatalf("after nine days without the hub %+v, found %+v", state.Last, hub.backupFinding(t))
	}
}

func TestTheOwnerHearsWhenThereWasNoGoodBackupFor36Hours(t *testing.T) {
	t.Parallel()
	hub := newHarness(t)
	hub.look(t)
	good := hub.state(t).Last.Name
	hub.unmount(t)
	hub.passes(19 * time.Hour)
	hub.look(t)
	state := hub.state(t)
	if state.Problem == nil || !strings.Contains(state.Problem.Reason, "is its disk mounted?") || state.Last.Name != good {
		t.Fatalf("after a failure %+v", state)
	}
	if want := hub.now.Add(firstRetry); state.NextAt == nil || !state.NextAt.Equal(want) {
		t.Fatalf("the next try is at %v, want %v", state.NextAt, want)
	}
	tries := func() (count int) {
		if err := hub.pool.QueryRow(t.Context(), "SELECT count(*) FROM backup_runs WHERE problem IS NOT NULL").Scan(&count); err != nil {
			t.Fatal(err)
		}
		return count
	}
	hub.passes(time.Minute)
	hub.look(t)
	if count := tries(); count != 1 {
		t.Fatalf("%d tries within a minute", count)
	}
	if found := hub.backupFinding(t); found.Level != 0 {
		t.Fatalf("found %+v after 19 hours", found)
	}
	hub.passes(18 * time.Hour)
	hub.look(t)
	found := hub.backupFinding(t)
	if found.Level != 1 || !found.Sure || found.Title.String() != "The hub has made no backup for 37 hours" || !strings.Contains(found.Detail.String(), "mounted") || found.Action.IsEmpty() {
		t.Fatalf("found %+v after 37 hours", found)
	}

	hub.mark(t)
	hub.passes(lastRetry)
	hub.look(t)
	if state := hub.state(t); state.Problem != nil || state.Last.Name == good {
		t.Fatalf("after it works again %+v", state)
	}
	if found := hub.backupFinding(t); found.Level != 0 || found.Over.IsEmpty() {
		t.Fatalf("found %+v after it works again", found)
	}
}

func TestABackupThatCannotBeRestoredIsToldAtOnce(t *testing.T) {
	t.Parallel()
	hub := newHarness(t)
	hub.look(t)
	hub.run(t, "UPDATE backup_runs SET problem = 'the trial found a broken table'")
	found := hub.backupFinding(t)
	if found.Level != 1 || !found.Sure || !strings.Contains(found.Title.String(), "cannot be restored") || found.Detail.String() != "the trial found a broken table" {
		t.Fatalf("found %+v", found)
	}
}

func TestABackupIsTriedOnceAWeek(t *testing.T) {
	t.Parallel()
	hub := newHarness(t)
	hub.run(t, "UPDATE backup_settings SET tried_at = NULL")
	triedAt := func() time.Time {
		settings, err := hub.service.queries.GetSettings(t.Context())
		if err != nil || settings.TriedAt == nil {
			t.Fatalf("settings = %+v, %v", settings, err)
		}
		return *settings.TriedAt
	}
	start := hub.now
	hub.look(t)
	if !triedAt().Equal(start) {
		t.Fatal("the first backup was not tried")
	}
	for range 7 {
		hub.passes(24 * time.Hour)
		hub.look(t)
	}
	if !triedAt().Equal(start.Add(trialEvery)) {
		t.Fatalf("tried at %v", triedAt())
	}
	if problem := hub.state(t).Problem; problem != nil {
		t.Fatal(problem.Reason)
	}
}

func TestTheOwnerChoosesTheHourTheNumberAndOff(t *testing.T) {
	t.Parallel()
	hub := newHarness(t)
	for range 4 {
		hub.look(t)
		hub.passes(24 * time.Hour)
	}
	response := hub.api.Patch("/backup-settings", map[string]any{"hour": 3, "timeZone": "Asia/Tokyo", "kept": 2})
	coretest.WantStatus(t, response.Code, http.StatusOK)
	hub.look(t)
	state := coretest.Decode[BackupState](t, response.Body.Bytes())
	if state.Hour != 3 || state.TimeZone != "Asia/Tokyo" || state.Kept != 2 {
		t.Fatalf("changed to %+v", state)
	}
	if want := time.Date(2026, 12, 26, 18, 0, 0, 0, time.UTC); !hub.state(t).NextAt.Equal(want) {
		t.Fatalf("the next one is at %v, want 3 o'clock in Tokyo, %v", hub.state(t).NextAt, want)
	}
	if kept, err := hub.service.list(); err != nil || len(kept) != 2 {
		t.Fatalf("kept %v, %v", kept, err)
	}
	if entries := hub.Audit.Entries(); len(entries) != 1 || entries[0].Action != changeAction {
		t.Fatalf("recorded %v", entries)
	}

	coretest.WantStatus(t, hub.api.Patch("/backup-settings", map[string]any{"enabled": false}).Code, http.StatusOK)
	hub.passes(30 * 24 * time.Hour)
	last := hub.state(t).Last.Name
	hub.look(t)
	if state := hub.state(t); state.Last.Name != last || state.NextAt != nil || hub.backupFinding(t).Level != 0 {
		t.Fatalf("off, but %+v", state)
	}
	hub.unmount(t)
	coretest.WantStatus(t, hub.api.Patch("/backup-settings", map[string]any{"enabled": true}).Code, http.StatusOK)
	hub.look(t)
	if found := hub.backupFinding(t); found.Level != 0 {
		t.Fatalf("found %+v right after it was turned on", found)
	}

	for _, wrong := range []map[string]any{{"timeZone": "Local"}, {"timeZone": "Mars/Base"}, {"hour": 24}, {"kept": 1}, {"kept": 1000}} {
		coretest.WantStatus(t, hub.api.Patch("/backup-settings", wrong).Code, http.StatusUnprocessableEntity)
	}
}

func TestABackupIsMadeWhenSomebodyAsks(t *testing.T) {
	t.Parallel()
	hub := newHarness(t)
	hub.run(t, "UPDATE backup_settings SET enabled = false")
	ctx, stop := context.WithCancel(t.Context())
	ended := make(chan error, 1)
	go func() { ended <- hub.service.Run(ctx) }()
	coretest.WantStatus(t, hub.api.Post("/backups").Code, http.StatusAccepted)
	until.True(t, "a backup is made", func() bool { return hub.state(t).Last != nil })
	stop()
	if err := until.Received(t, ended); err != nil {
		t.Fatal(err)
	}
}

func TestAHubThatStartsRemovesWhatAnInterruptedRestoreLeft(t *testing.T) {
	t.Parallel()
	hub := newHarness(t)
	staging := filepath.Join(hub.Dependencies.Config.FilesDir, ".restore")
	if err := os.Mkdir(staging, 0o700); err != nil {
		t.Fatal(err)
	}
	hub.write(t, ".restore/a file", "on its way back")
	ctx, stop := context.WithCancel(t.Context())
	ended := make(chan error, 1)
	go func() { ended <- hub.service.Run(ctx) }()
	until.True(t, "the files are removed", func() bool {
		_, err := os.Lstat(staging)
		return errors.Is(err, fs.ErrNotExist)
	})
	stop()
	if err := until.Received(t, ended); err != nil {
		t.Fatal(err)
	}
}

func TestANewHubTellsWhenItsFirstBackupComes(t *testing.T) {
	t.Parallel()
	hub := newHarness(t)
	ctx, stop := context.WithCancel(t.Context())
	ended := make(chan error, 1)
	go func() { ended <- hub.service.Run(ctx) }()
	until.True(t, "the hub waits before its first backup", func() bool {
		next := hub.state(t).NextAt
		return next != nil && next.Equal(hub.now.Add(firstDelay))
	})
	stop()
	if err := until.Received(t, ended); err != nil {
		t.Fatal(err)
	}
}

func TestDamagedFilesAreCounted(t *testing.T) {
	t.Parallel()
	hub := newHarness(t)
	id := uuid.Must(uuid.NewV7())
	checksum := sha256.Sum256([]byte("a photo"))
	hub.run(t, "INSERT INTO files (id, device_id, name, size_bytes, received_bytes, sha256, completed_at) VALUES ($1, 'n', 'photo', 7, 7, $2, now())", id, checksum[:])
	hub.write(t, id.String(), "a photu")
	hub.look(t)
	if state := hub.state(t); state.DamagedFiles != 1 || state.LostFiles != 0 {
		t.Fatalf("state %+v", state)
	}
	hub.passes(24 * time.Hour)
	hub.look(t)
	if state := hub.state(t); state.DamagedFiles != 1 || state.LostFiles != 1 {
		t.Fatalf("a day later %+v", state)
	}
}

func TestTheNightInTheZoneOfTheOwner(t *testing.T) {
	t.Parallel()
	at := func(text string) time.Time {
		parsed, err := time.Parse(time.RFC3339, text)
		if err != nil {
			t.Fatal(err)
		}
		return parsed
	}
	for name, test := range map[string]struct {
		now, zone      string
		hour           int
		previous, next string
	}{
		"before the hour":            {"2026-06-10T01:00:00Z", "UTC", 4, "2026-06-09T04:00:00Z", "2026-06-10T04:00:00Z"},
		"at the hour":                {"2026-06-10T04:00:00Z", "UTC", 4, "2026-06-10T04:00:00Z", "2026-06-11T04:00:00Z"},
		"summer in Berlin":           {"2026-06-10T12:00:00Z", "Europe/Berlin", 4, "2026-06-10T02:00:00Z", "2026-06-11T02:00:00Z"},
		"the clock goes forward":     {"2026-03-28T12:00:00Z", "Europe/Berlin", 2, "2026-03-28T01:00:00Z", "2026-03-29T01:00:00Z"},
		"the clock goes back":        {"2026-10-24T12:00:00Z", "Europe/Berlin", 4, "2026-10-24T02:00:00Z", "2026-10-25T03:00:00Z"},
		"another day at the owner":   {"2026-06-10T20:00:00Z", "Asia/Tokyo", 4, "2026-06-10T19:00:00Z", "2026-06-11T19:00:00Z"},
		"midnight on New Year's Eve": {"2026-12-31T23:30:00Z", "UTC", 0, "2026-12-31T00:00:00Z", "2027-01-01T00:00:00Z"},
	} {
		zone, err := loadZone(test.zone)
		if err != nil {
			t.Fatal(err)
		}
		previous, next := around(at(test.now), test.hour, zone)
		if !previous.Equal(at(test.previous)) || !next.Equal(at(test.next)) {
			t.Errorf("%s: around() = %v and %v", name, previous, next)
		}
	}
}

func TestOnlyAPersonTurnsBackupsOff(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	machine := coretest.Serve(t, h.service, coretest.Machine)

	for _, change := range []map[string]any{{"enabled": false}, {"kept": 2}} {
		coretest.WantStatus(t, machine.Patch("/backup-settings", change).Code, http.StatusForbidden)
	}
	response := machine.Get("/backup-state")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if state := coretest.Decode[BackupState](t, response.Body.Bytes()); !state.Enabled || state.Kept == 2 {
		t.Fatalf("a machine changed the backups to %+v", state)
	}
}
