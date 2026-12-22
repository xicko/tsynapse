package databasetest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/xicko/tsynapse/server/internal/database"
)

const defaultURL = "postgres://tsynapse:tsynapse@127.0.0.1:54820/tsynapse"

const templateLock = 7420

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
	template := prepareTemplate(t, admin, adminURL)

	name := "test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	execute(t, admin, "CREATE DATABASE "+name+" TEMPLATE "+template)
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

func prepareTemplate(t *testing.T, admin *pgx.Conn, adminURL string) string {
	t.Helper()
	template := "template_" + migrationsHash(t)
	execute(t, admin, "SELECT pg_advisory_lock($1)", templateLock)
	defer execute(t, admin, "SELECT pg_advisory_unlock($1)", templateLock)

	var ready bool
	err := admin.QueryRow(t.Context(),
		"SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1 AND datistemplate)", template).Scan(&ready)
	if err != nil {
		t.Fatal(err)
	}
	if ready {
		return template
	}
	execute(t, admin, "DROP DATABASE IF EXISTS "+template)
	execute(t, admin, "CREATE DATABASE "+template)
	if err := database.Migrate(t.Context(), withDatabase(t, adminURL, template)); err != nil {
		t.Fatal(err)
	}
	execute(t, admin, "ALTER DATABASE "+template+" IS_TEMPLATE true")
	return template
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
