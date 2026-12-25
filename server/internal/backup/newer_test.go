package backup

import (
	"slices"
	"testing"
	"testing/fstest"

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
