package backup

import (
	"slices"
	"testing"
	"testing/fstest"
	"time"

	"github.com/xicko/tsynapse/server/internal/database"
)

func TestABackupKeepsWorkingAfterGoingBack(t *testing.T) {
	t.Parallel()
	place := newKeptPlace(t)
	known, err := database.AppliedVersions(t.Context(), place.pool)
	if err != nil {
		t.Fatal(err)
	}
	place.fill(t)
	place.addNote(t, "a note")
	newer := fstest.MapFS{"29990101000000_newer.sql": {Data: []byte(`-- +goose Up
CREATE TABLE "a colour" (id integer PRIMARY KEY, name text NOT NULL, "it's" jsonb);
ALTER TABLE notes ADD COLUMN colour_id integer REFERENCES "a colour" (id) ON DELETE SET NULL;
INSERT INTO "a colour" VALUES (1, E'red\tor\nnot', '{"a": 1}');
UPDATE notes SET colour_id = 1;
`)}}
	if err := database.Apply(t.Context(), place.DatabaseURL, newer); err != nil {
		t.Fatal(err)
	}
	saved := place.keep(t, savedAt, "")
	if err := place.vault.Try(t.Context(), place.Place, saved.Name); err != nil {
		t.Fatalf("Try() = %v", err)
	}
	place.leave(t)
	restored, err := place.restore(t, saved.Name, Options{Replace: true})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"a colour", "notes.colour_id"}; !slices.Equal(restored.LeftOut, want) {
		t.Errorf("left out = %q, want %q", restored.LeftOut, want)
	}
	if notes := place.list(t, "SELECT body FROM notes"); !slices.Equal(notes, []string{"a note"}) {
		t.Errorf("notes = %q", notes)
	}
	if applied, err := database.AppliedVersions(t.Context(), place.pool); err != nil || !slices.Equal(applied, known) {
		t.Errorf("applied = %v, %v, want %v", applied, err, known)
	}
	if err := database.Apply(t.Context(), place.DatabaseURL, newer); err != nil {
		t.Errorf("the newer version cannot come back: %v", err)
	}
}

func TestABackupComesBackWithRowsThatOnlyANewerVersionAllows(t *testing.T) {
	t.Parallel()
	place := newKeptPlace(t)
	place.fill(t)
	newer := fstest.MapFS{"29990101000000_newer.sql": {Data: []byte(`-- +goose Up
ALTER TABLE agent_events DROP CONSTRAINT agent_events_kind_check, DROP CONSTRAINT agent_events_session_id_fkey;
ALTER TABLE agent_events ADD CONSTRAINT agent_events_kind_check CHECK (kind <> '');
ALTER TABLE device_batteries DROP CONSTRAINT device_batteries_pkey;
ALTER TABLE notes ALTER COLUMN device_name DROP NOT NULL;
DROP INDEX notes_idempotency_idx;
`)}}
	if err := database.Apply(t.Context(), place.DatabaseURL, newer); err != nil {
		t.Fatal(err)
	}
	place.run(t, `INSERT INTO agent_events (session_id, sequence, kind, body, at) VALUES
		('0197c0de-0000-7000-8000-0000000000aa', 10, 'of a later kind', '', now()), ('0197c0de-0000-7000-8000-0000000000bb', 1, 'message', 'of no session', now())`)
	place.run(t, "INSERT INTO device_batteries SELECT * FROM device_batteries")
	place.run(t, "INSERT INTO notes (device_id, device_name, body, idempotency_key) VALUES ('nDESK2CNTRL', NULL, 'one', 'the same key'), ('nDESK2CNTRL', NULL, 'two', 'the same key')")
	rows := func() map[string]string {
		contents := place.hubPlace.contents(t)
		for _, form := range []string{"applied", "columns", "indexes", "rules"} {
			delete(contents, form)
		}
		return contents
	}
	want := rows()

	for hours, saved := range []string{"by the newer version", "by this version after going back"} {
		kept := place.keep(t, savedAt.Add(time.Duration(hours)*time.Hour), "")
		if err := place.vault.Try(t.Context(), place.Place, kept.Name); err != nil {
			t.Fatalf("saved %s: Try() = %v", saved, err)
		}
		place.leave(t)
		if _, err := place.restore(t, kept.Name, Options{Replace: true}); err != nil {
			t.Fatalf("saved %s: %v", saved, err)
		}
		wantSame(t, rows(), want)
	}

	if _, err := place.pool.Exec(t.Context(), "UPDATE agent_sessions SET approval_policy = 'of a later kind'"); err == nil {
		t.Error("a rule that no row breaks gave way, too")
	}
	place.leave(t)
	if err := database.Apply(t.Context(), place.DatabaseURL, newer); err != nil {
		t.Errorf("the newer version cannot come back: %v", err)
	}
}
