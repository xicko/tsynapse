package databasetest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/xicko/tsynapse/server/internal/database"
)

const defaultURL = "postgres://tsynapse:tsynapse@127.0.0.1:54821/tsynapse"

const (
	templateLock  = 7420
	keptTemplates = 20
	longestTest   = time.Hour
)

func New(t *testing.T) *pgxpool.Pool {
	t.Helper()
	adminURL := os.Getenv("TSYN_TEST_DATABASE_URL")
	if adminURL == "" {
		adminURL = defaultURL
	}
	admin, err := pgx.Connect(t.Context(), adminURL)
	if err != nil {
		t.Fatalf("reach the test database, start it with pnpm server:db: %v", err)
	}
	template := "template_" + migrationsHash(t)
	id, err := uuid.NewV7()
	if err != nil {
		t.Fatal(err)
	}
	name := "test_" + strings.ReplaceAll(id.String(), "-", "")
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
	sweep(t, admin)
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

func sweep(t *testing.T, admin *pgx.Conn) {
	t.Helper()
	rows, err := admin.Query(t.Context(), `
		SELECT datname FROM pg_database WHERE datname LIKE 'test\_%' AND datname < $1
		UNION ALL
		(SELECT datname FROM pg_database WHERE datname LIKE 'template\_%' AND datistemplate ORDER BY oid DESC OFFSET $2)`,
		fmt.Sprintf("test_%012x", time.Now().Add(-longestTest).UnixMilli()), keptTemplates)
	if err != nil {
		t.Fatal(err)
	}
	unused, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range unused {
		if strings.HasPrefix(name, "template_") {
			execute(t, admin, "ALTER DATABASE "+name+" IS_TEMPLATE false")
		}
		execute(t, admin, "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)")
	}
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
