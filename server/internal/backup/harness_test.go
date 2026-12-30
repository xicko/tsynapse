package backup

import (
	"archive/tar"
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/xicko/tsynapse/server/internal/backup/store"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
)

var (
	savedAt    = time.Date(2026, 12, 22, 9, 30, 0, 0, time.UTC)
	finishedID = uuid.MustParse("0197c0de-0000-7000-8000-000000000001")
	startedID  = uuid.MustParse("0197c0de-0000-7000-8000-000000000002")
)

type hubPlace struct {
	Place
	pool *pgxpool.Pool
}

func newPlace(t *testing.T) hubPlace {
	t.Helper()
	pool := databasetest.New(t)
	return hubPlace{Place: Place{DatabaseURL: pool.Config().ConnString(), FilesDir: t.TempDir()}, pool: pool}
}

func newEmptyPlace(t *testing.T) hubPlace {
	t.Helper()
	place := newPlace(t)
	place.run(t, "DROP SCHEMA public CASCADE")
	place.run(t, "CREATE SCHEMA public")
	place.leave(t)
	return place
}

func (p hubPlace) run(t *testing.T, statement string, arguments ...any) {
	t.Helper()
	if _, err := p.pool.Exec(t.Context(), statement, arguments...); err != nil {
		t.Fatalf("%s: %v", statement, err)
	}
}

func (p hubPlace) administer(t *testing.T, statement string) {
	t.Helper()
	settings := p.pool.Config().ConnConfig.Copy()
	settings.Database = maintenanceDatabase
	ctx := context.WithoutCancel(t.Context())
	connection, err := pgx.ConnectConfig(ctx, settings)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := connection.Exec(ctx, statement); err != nil {
		t.Fatalf("%s: %v", statement, err)
	}
	if err := connection.Close(ctx); err != nil {
		t.Fatal(err)
	}
}

func (p hubPlace) leave(t *testing.T) {
	t.Helper()
	p.pool.Reset()
	until.True(t, "the pool keeps no connection", func() bool {
		connection, err := pgx.Connect(t.Context(), p.DatabaseURL)
		if err != nil {
			t.Fatal(err)
		}
		others, err := store.New(connection).CountOtherClients(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if err := connection.Close(t.Context()); err != nil {
			t.Fatal(err)
		}
		return others == 0
	})
}

func (p hubPlace) write(t *testing.T, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(p.FilesDir, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func (p hubPlace) fill(t *testing.T) {
	t.Helper()
	for _, statement := range []string{
		"UPDATE settings SET wake_enabled = false",
		`INSERT INTO devices (id, name, hostname, os, addresses, tags, online, last_seen_at) VALUES
			('nPHONE1CNTRL', 'phone.example.ts.net', E'tab\there \\ and \\N', 'android', '{100.64.0.7,fd7a:115c:a1e0::7}', '{tag:a,"tag, b"}', true, '2026-12-21 23:59:59.123456+01'),
			('nDESK2CNTRL', 'desk.example.ts.net', '', 'linux', '{}', '{}', false, NULL)`,
		"INSERT INTO device_configs (device_id, mac_address, adb_port) VALUES ('nPHONE1CNTRL', '02:00:5e:10:00:01', 5555)",
		"INSERT INTO device_batteries VALUES ('nPHONE1CNTRL', 81, true, now())",
		"INSERT INTO push_tokens (device_id, provider, token) VALUES ('nPHONE1CNTRL', 'fcm', 'invented-token')",
		"INSERT INTO notification_sources (id, device_id, platform, app_id, app_name) VALUES (7, 'nPHONE1CNTRL', 'android', 'com.example.chat', '')",
		`INSERT INTO notifications (source_id, title, body, posted_at) VALUES
			(7, 'Ünïcode ☕ 日本', E'two\nlines\r\n\\.\n', now())`,
		`INSERT INTO recent_notifications (fingerprint, stored_at, posted_at) VALUES ('\x00ff0a5c', now(), now())`,
		"INSERT INTO notification_rules (kind, pattern) VALUES ('text', 'a%b')",
		"INSERT INTO notification_limited_rules (kind, pattern, only_collects, with_text) VALUES ('app', 'com.example.chat', false, 'offer')",
		`INSERT INTO agent_sessions (id, node_id, provider, directory, title, prompt, approval_policy, state, created_by) VALUES
			('0197c0de-0000-7000-8000-0000000000aa', 'nDESK2CNTRL', 'claude', '/srv/code', 'A title', 'A prompt', 'ask', 'idle', 'me@example.com')`,
		`INSERT INTO agent_events (session_id, sequence, kind, body, at)
			SELECT '0197c0de-0000-7000-8000-0000000000aa', number, 'message', repeat(number::text || E'\n', 400000), now() FROM generate_series(1, 9) number`,
	} {
		p.run(t, statement)
	}
	p.addFiles(t)
}

func (p hubPlace) addFiles(t *testing.T) {
	t.Helper()
	p.run(t, "INSERT INTO files (id, device_id, name, size_bytes, received_bytes, sha256, completed_at) VALUES ($1, 'nPHONE1CNTRL', 'a photo.jpg', 13, 13, decode(repeat('ab', 32), 'hex'), now())", finishedID)
	p.run(t, "INSERT INTO files (id, device_id, name, size_bytes, received_bytes) VALUES ($1, 'nPHONE1CNTRL', 'half.bin', 100, 4)", startedID)
	p.write(t, finishedID.String(), "whole content")
	p.write(t, startedID.String(), "half, and what was not confirmed")
	p.write(t, markerName, p.storeID(t))
}

func (p hubPlace) addNote(t *testing.T, body string) {
	t.Helper()
	p.run(t, "INSERT INTO notes (device_id, device_name, body) VALUES ('nDESK2CNTRL', 'desk', $1)", body)
}

func (p hubPlace) storeID(t *testing.T) string {
	t.Helper()
	var id string
	if err := p.pool.QueryRow(t.Context(), "SELECT id::text FROM file_store").Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func (p hubPlace) save(t *testing.T) []byte {
	t.Helper()
	var output bytes.Buffer
	if _, err := Save(t.Context(), p.Place, &output, "test", savedAt); err != nil {
		t.Fatal(err)
	}
	return output.Bytes()
}

func (p hubPlace) list(t *testing.T, query string, arguments ...any) []string {
	t.Helper()
	rows, err := p.pool.Query(t.Context(), query, arguments...)
	if err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	values, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return values
}

func (p hubPlace) contents(t *testing.T) map[string]string {
	t.Helper()
	contents := map[string]string{
		"tables":  strings.Join(p.list(t, "SELECT tablename::text FROM pg_tables WHERE schemaname = 'public' ORDER BY 1"), "\n"),
		"columns": strings.Join(p.list(t, "SELECT concat_ws(' ', table_name, column_name, data_type, column_default, is_nullable, generation_expression) FROM information_schema.columns WHERE table_schema = 'public' ORDER BY 1"), "\n"),
		"indexes": strings.Join(p.list(t, "SELECT indexdef::text FROM pg_indexes WHERE schemaname = 'public' ORDER BY 1"), "\n"),
		"rules":   strings.Join(p.list(t, "SELECT conrelid::regclass::text || pg_get_constraintdef(oid) FROM pg_constraint WHERE connamespace = 'public'::regnamespace ORDER BY 1"), "\n"),
		"applied": strings.Join(p.list(t, "SELECT version_id::text FROM goose_db_version WHERE is_applied ORDER BY version_id"), "\n"),
	}
	for name := range strings.SplitSeq(contents["tables"], "\n") {
		if name != "goose_db_version" {
			contents[name] = strings.Join(p.list(t, "SELECT (to_jsonb(row) - '{restored_at,restored_from}'::text[])::text FROM "+pgx.Identifier{name}.Sanitize()+" row ORDER BY 1"), "\n")
		}
	}
	return contents
}

func (p hubPlace) files(t *testing.T) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(p.FilesDir)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, entry := range entries {
		if entry.IsDir() {
			files[entry.Name()] = "a folder"
			continue
		}
		content, err := os.ReadFile(filepath.Join(p.FilesDir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		files[entry.Name()] = string(content)
	}
	return files
}

func (p hubPlace) confirmedFiles(t *testing.T) map[string]string {
	t.Helper()
	files := p.files(t)
	files[startedID.String()] = "half"
	return files
}

func (p hubPlace) wantNoLeftovers(t *testing.T) {
	t.Helper()
	name := p.pool.Config().ConnConfig.Database
	if left := p.list(t, "SELECT datname::text FROM pg_database WHERE datname IN ($1, $2)", name+newSuffix, name+oldSuffix); len(left) > 0 {
		t.Errorf("left behind: %v", left)
	}
	if _, staged := p.files(t)[stagingName]; staged {
		t.Error("the staged files were left behind")
	}
}

func wantSame(t *testing.T, got, want map[string]string) {
	t.Helper()
	for name, content := range want {
		if got[name] != content {
			t.Errorf("%s differs:\n%.300s\nwant\n%.300s", name, got[name], content)
		}
	}
	if len(got) != len(want) {
		t.Errorf("%d parts, want %d", len(got), len(want))
	}
}

func restore(ctx context.Context, into hubPlace, saved []byte, replace bool) error {
	_, err := Restore(ctx, into.Place, bytes.NewReader(saved), Options{Replace: replace})
	return err
}

func unpack(t *testing.T, content []byte) []byte {
	t.Helper()
	table, err := unpacked(bytes.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}
	rows, err := io.ReadAll(table)
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

func positionOf(t *testing.T, saved []byte, name string) (start, size int) {
	t.Helper()
	reader := bytes.NewReader(saved)
	archive := tar.NewReader(reader)
	for {
		header, err := archive.Next()
		if err != nil {
			t.Fatalf("find %s: %v", name, err)
		}
		if header.Name == name {
			return int(reader.Size()) - reader.Len(), int(header.Size)
		}
	}
}

func flipped(t *testing.T, saved []byte, name string) []byte {
	t.Helper()
	start, size := positionOf(t, saved, name)
	changed := bytes.Clone(saved)
	changed[start+size/2] ^= 0x20
	return changed
}
