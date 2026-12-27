package databasetest

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/database"
)

const defaultURL = "postgres://tsynapse:tsynapse@127.0.0.1:54821/tsynapse"

const (
	templateLock  = 7420
	ownerLock     = 7421
	keptTemplates = 20
	mostAtOnce    = 100
	longestWait   = 30 * time.Second

	tryOwnerLock = "pg_try_advisory_lock($1, hashtext(substring(datname from '^tested_[^_]+')))"
	freeOwner    = "SELECT pg_advisory_unlock($1, hashtext(substring($2 from '^tested_[^_]+')))"
)

var firstOfProcess sync.Once

func New(t *testing.T) *pgxpool.Pool {
	t.Helper()
	adminURL := cmp.Or(os.Getenv("TSYN_TEST_DATABASE_URL"), defaultURL)
	admin := connect(t, adminURL)
	firstOfProcess.Do(func() { removeAbandoned(t, admin) })
	waitForRoom(t, admin)
	template := "template_" + migrationsHash(t)
	name := newName()
	execute(t, admin, "SELECT pg_advisory_lock($1, hashtext($2))", ownerLock, name)
	for !copyTemplate(t, admin, template, name) {
		buildTemplate(t, admin, adminURL, template)
	}
	pool, err := database.Open(t.Context(), withDatabase(t, adminURL, name))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		if _, err := admin.Exec(context.Background(), "DROP DATABASE "+name+" WITH (FORCE)"); err != nil {
			t.Errorf("drop %s: %v", name, err)
		}
		if err := admin.Close(context.Background()); err != nil {
			t.Errorf("close the admin connection: %v", err)
		}
	})
	return pool
}

func newName() string {
	return "tested_" + strings.ReplaceAll(uuid.NewString(), "-", "")
}

func connect(t *testing.T, address string) *pgx.Conn {
	t.Helper()
	connection, err := pgx.Connect(t.Context(), address)
	if err != nil {
		t.Fatalf("reach the test database, start it with pnpm server:db: %v", err)
	}
	return connection
}

func copyTemplate(t *testing.T, admin *pgx.Conn, template, name string) bool {
	t.Helper()
	execute(t, admin, "SELECT pg_advisory_lock_shared($1)", templateLock)
	defer execute(t, admin, "SELECT pg_advisory_unlock_shared($1)", templateLock)
	if !isReady(t, admin, template) {
		return false
	}
	execute(t, admin, "CREATE DATABASE "+name+" TEMPLATE "+template)
	return true
}

func buildTemplate(t *testing.T, admin *pgx.Conn, adminURL, template string) {
	t.Helper()
	execute(t, admin, "SELECT pg_advisory_lock($1)", templateLock)
	defer execute(t, admin, "SELECT pg_advisory_unlock($1)", templateLock)
	if isReady(t, admin, template) {
		return
	}
	removeOldTemplates(t, admin)
	execute(t, admin, "DROP DATABASE IF EXISTS "+template)
	execute(t, admin, "CREATE DATABASE "+template)
	if err := database.Migrate(t.Context(), withDatabase(t, adminURL, template)); err != nil {
		t.Fatal(err)
	}
	execute(t, admin, "ALTER DATABASE "+template+" IS_TEMPLATE true")
}

func isReady(t *testing.T, admin *pgx.Conn, template string) bool {
	t.Helper()
	var ready bool
	err := admin.QueryRow(t.Context(),
		"SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1 AND datistemplate)", template).Scan(&ready)
	if err != nil {
		t.Fatal(err)
	}
	return ready
}

func removeAbandoned(t *testing.T, admin *pgx.Conn) {
	t.Helper()
	for _, name := range namesFrom(t, admin, `
		SELECT datname FROM pg_database
		WHERE datname LIKE 'tested\_%' AND `+tryOwnerLock, ownerLock) {
		execute(t, admin, "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)")
		execute(t, admin, freeOwner, ownerLock, name)
	}
}

func removeOldTemplates(t *testing.T, admin *pgx.Conn) {
	t.Helper()
	for _, name := range namesFrom(t, admin, `
		SELECT datname FROM pg_database
		WHERE datname LIKE 'template\_%' AND datistemplate ORDER BY oid DESC OFFSET $1`, keptTemplates) {
		execute(t, admin, "ALTER DATABASE "+name+" IS_TEMPLATE false")
		execute(t, admin, "DROP DATABASE "+name+" WITH (FORCE)")
	}
}

func waitForRoom(t *testing.T, admin *pgx.Conn) {
	t.Helper()
	for deadline := time.Now().Add(longestWait); clock.AwakeUntil(deadline) > 0; time.Sleep(100 * time.Millisecond) {
		if len(namesFrom(t, admin, `SELECT datname FROM pg_database WHERE datname LIKE 'tested\_%'`)) < mostAtOnce {
			return
		}
	}
}

func namesFrom(t *testing.T, admin *pgx.Conn, query string, arguments ...any) []string {
	t.Helper()
	rows, err := admin.Query(t.Context(), query, arguments...)
	if err != nil {
		t.Fatal(err)
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return names
}

func migrationsHash(t *testing.T) string {
	t.Helper()
	migrations, err := database.Migrations()
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.New()
	err = fs.WalkDir(migrations, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := fs.ReadFile(migrations, path)
		if err != nil {
			return err
		}
		digest.Write([]byte(path))
		digest.Write(content)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(digest.Sum(nil))[:16]
}

func withDatabase(t *testing.T, address, name string) string {
	t.Helper()
	parsed, err := url.Parse(address)
	if err != nil {
		t.Fatal(err)
	}
	parsed.Path = "/" + name
	return parsed.String()
}

func execute(t *testing.T, connection *pgx.Conn, statement string, arguments ...any) {
	t.Helper()
	if _, err := connection.Exec(t.Context(), statement, arguments...); err != nil {
		t.Fatalf("%s: %v", statement, err)
	}
}
