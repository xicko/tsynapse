package backups

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
)

type harness struct {
	*coretest.Fixture

	pool    *pgxpool.Pool
	service *Service
	api     humatest.TestAPI
	trust   coretest.Trust
	now     time.Time
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	pool := databasetest.New(t)
	made := &harness{Fixture: coretest.New(pool), pool: pool, now: time.Date(2026, 12, 22, 9, 30, 0, 0, time.UTC)}
	made.Dependencies.Config.DatabaseURL = pool.Config().ConnString()
	made.Dependencies.Config.FilesDir = t.TempDir()
	made.Dependencies.Now = func() time.Time { return made.now }
	made.run(t, "UPDATE backup_settings SET enabled_at = $1, tried_at = $1", made.now)
	made.service = New(made.Dependencies)
	made.service.UseTrust(&made.trust)
	made.api = coretest.Serve(t, made.service, coretest.Caller)
	made.mark(t)
	return made
}

func (h *harness) mark(t *testing.T) {
	t.Helper()
	var id string
	if err := h.pool.QueryRow(t.Context(), "SELECT id::text FROM file_store").Scan(&id); err != nil {
		t.Fatal(err)
	}
	h.write(t, ".tsynapse", id)
}

func (h *harness) unmount(t *testing.T) {
	t.Helper()
	h.write(t, ".tsynapse", "another disk")
}

func (h *harness) write(t *testing.T, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(h.Dependencies.Config.FilesDir, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func (h *harness) run(t *testing.T, statement string, arguments ...any) {
	t.Helper()
	if _, err := h.pool.Exec(t.Context(), statement, arguments...); err != nil {
		t.Fatalf("%s: %v", statement, err)
	}
}

func (h *harness) look(t *testing.T) {
	t.Helper()
	if err := h.service.look(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func (h *harness) state(t *testing.T) BackupState {
	t.Helper()
	response := h.api.Get("/backup-state")
	coretest.WantStatus(t, response.Code, 200)
	return coretest.Decode[BackupState](t, response.Body.Bytes())
}

func (h *harness) passes(duration time.Duration) {
	h.now = h.now.Add(duration)
}

func (h *harness) backupFinding(t *testing.T) core.Finding {
	t.Helper()
	return onlyFinding(t, h.service.lookAtBackups)
}

func (h *harness) copiesFinding(t *testing.T) core.Finding {
	t.Helper()
	return onlyFinding(t, h.service.lookAtCopies)
}

func onlyFinding(t *testing.T, look func(context.Context) ([]core.Finding, error)) core.Finding {
	t.Helper()
	found, err := look(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 || found[0].Subject != hubSubject {
		t.Fatalf("found %+v, want one finding about the hub", found)
	}
	return found[0]
}
