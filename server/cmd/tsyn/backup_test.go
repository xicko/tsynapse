package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/database"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func useSettings(t *testing.T, settings config.Hub) {
	t.Helper()
	t.Setenv("TSYN_ENV", string(settings.Environment))
	t.Setenv("TSYN_LISTEN", settings.Listen)
	t.Setenv("TSYN_DATABASE_URL", settings.DatabaseURL)
	t.Setenv("TSYN_FILES_DIR", settings.FilesDir)
}

func emptyHub(t *testing.T) config.Hub {
	t.Helper()
	pool := databasetest.New(t)
	settings := hubSettings(t, pool.Config().ConnString(), t.TempDir())
	if _, err := pool.Exec(t.Context(), "DROP SCHEMA public CASCADE; CREATE SCHEMA public"); err != nil {
		t.Fatal(err)
	}
	pool.Close()
	return settings
}

func upload(t *testing.T, address, content string) string {
	t.Helper()
	body, err := json.Marshal(map[string]any{"name": "letter.txt", "sizeBytes": len(content)})
	if err != nil {
		t.Fatal(err)
	}
	var created struct {
		ID string `json:"id"`
	}
	answer := call(t, http.MethodPost, address+"/api/v1/uploads", string(body), map[string]string{"Content-Type": "application/json"})
	if err := json.Unmarshal(answer, &created); err != nil {
		t.Fatal(err)
	}
	call(t, http.MethodPatch, address+"/api/v1/uploads/"+created.ID, content, map[string]string{
		"Content-Type":  "application/offset+octet-stream",
		"Upload-Offset": "0",
	})
	return created.ID
}

func TestAHubOnARestoredBackupHasEverything(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	const letter = "the content of a file"
	old := emptyHub(t)
	address, stop := startHub(t, old)
	file := upload(t, address, letter)
	call(t, http.MethodPost, address+"/api/v1/notes", `{"body":"a note"}`, map[string]string{"Content-Type": "application/json"})

	allowMuch(t, old)
	var saved bytes.Buffer
	useSettings(t, old)
	if err := run(t.Context(), []string{"backup"}, strings.NewReader(""), &saved); err != nil {
		t.Fatalf("save a hub that runs: %v", err)
	}
	stop()

	replacement := emptyHub(t)
	useSettings(t, replacement)
	if err := run(t.Context(), []string{"restore"}, bytes.NewReader(saved.Bytes()), io.Discard); err != nil {
		t.Fatal(err)
	}
	useSettings(t, replacement)
	if err := run(t.Context(), []string{"restore"}, bytes.NewReader(saved.Bytes()), io.Discard); err == nil || !strings.Contains(err.Error(), "--replace") {
		t.Errorf("a second restore without --replace = %v", err)
	}

	replacement.TrustedNodes = config.TrustedNodes{nodelink.CapabilityADB: {IDs: []string{"nDESK2CNTRL"}}}
	address, _ = startHub(t, replacement)
	if content := call(t, http.MethodGet, address+"/api/v1/files/"+file+"/content", "", nil); string(content) != letter {
		t.Errorf("the file has %q", content)
	}
	if notes := call(t, http.MethodGet, address+"/api/v1/notes", "", nil); !strings.Contains(string(notes), "a note") {
		t.Errorf("notes = %s", notes)
	}
	until.True(t, "the hub says what is allowed since the restore", func() bool {
		problems := string(call(t, http.MethodGet, address+"/api/v1/problems", "", nil))
		return strings.Contains(problems, "attic may run coding agents and offer a shell.") && strings.Contains(problems, `"endsByHand":true`)
	})
	if jobs := call(t, http.MethodGet, address+"/api/v1/jobs", "", nil); !strings.Contains(string(jobs), `"waitsForYes":true`) {
		t.Errorf("the saved command runs without a new yes: %s", jobs)
	}
}

func allowMuch(t *testing.T, settings config.Hub) {
	t.Helper()
	connection, err := pgx.Connect(t.Context(), settings.DatabaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close(t.Context())
	for _, statement := range []string{
		"INSERT INTO nodes (id, name, version, os, arch, capabilities, connected_at) VALUES ('nATTIC3CNTRL', 'attic.example.ts.net', '1', 'linux', 'amd64', '{agent,terminal}', now())",
		`INSERT INTO node_grants (node_id, capability, granted_by_login, granted_by_device, granted_by_name, granted_at)
			SELECT id, unnest(capabilities), 'me@example.com', 'nPHONE1CNTRL', 'phone', now() FROM nodes`,
		`INSERT INTO jobs (name, kind, schedule, time_zone, parameters, enabled, created_at, updated_at, allowed_at, allowed_by)
			VALUES ('restart', 'command', '', 'UTC', '{"command":{"nodeId":"nATTIC3CNTRL","line":"true","icon":"restart"}}', true, now(), now(), now(), 'phone')`,
	} {
		if _, err := connection.Exec(t.Context(), statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}
}

func TestMigrateRefusesADatabaseOfANewerVersion(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	settings := emptyHub(t)
	settings.Environment = config.Production
	t.Setenv("TSYN_ALLOWED_LOGINS", "me@example.com")
	migrate := func() error {
		useSettings(t, settings)
		return run(t.Context(), []string{"migrate"}, strings.NewReader(""), io.Discard)
	}
	for range 2 {
		if err := migrate(); err != nil {
			t.Fatal(err)
		}
	}
	connection, err := pgx.Connect(t.Context(), settings.DatabaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close(t.Context())
	if _, err := connection.Exec(t.Context(), "INSERT INTO goose_db_version (version_id, is_applied) VALUES (29990101000000, true)"); err != nil {
		t.Fatal(err)
	}
	if err := migrate(); err != nil {
		t.Fatalf("migrate = %v after a migration that says nothing", err)
	}
	if _, err := connection.Exec(t.Context(), "INSERT INTO breaking_migrations (version) VALUES (29990101000000)"); err != nil {
		t.Fatal(err)
	}
	if err := migrate(); !errors.Is(err, database.ErrNewer) {
		t.Fatalf("migrate = %v", err)
	}
}

func TestHealthSaysWhetherTheHubAnswers(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	settings := emptyHub(t)
	useSettings(t, settings)
	if err := run(t.Context(), []string{"health"}, strings.NewReader(""), io.Discard); err == nil {
		t.Error("a hub that does not run is healthy")
	}
	startHub(t, settings)
	useSettings(t, settings)
	if err := run(t.Context(), []string{"health"}, strings.NewReader(""), io.Discard); err != nil {
		t.Error(err)
	}
}
