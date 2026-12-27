package hub

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/xicko/tsynapse/server/internal/backup"
	"github.com/xicko/tsynapse/server/internal/backuplink"
	"github.com/xicko/tsynapse/server/internal/backups"
	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/files"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/copies"
)

var owner = identity.Caller{Login: "me@example.com", DeviceID: "phone", DeviceName: "phone.example.ts.net"}

type livingHub struct {
	tailnet
	pool     *pgxpool.Pool
	filesDir string
	stop     func()
}

func newLivingHub(t *testing.T) livingHub {
	t.Helper()
	pool := databasetest.New(t)
	for _, caller := range []identity.Caller{owner, desk} {
		system := map[string]string{owner.DeviceID: "android"}[caller.DeviceID]
		_, err := pool.Exec(t.Context(), "INSERT INTO devices (id, name, hostname, os, addresses, online) VALUES ($1, $2, $2, $3, '{100.64.0.7}', true)", caller.DeviceID, caller.DeviceName, system)
		if err != nil {
			t.Fatal(err)
		}
	}
	return startLivingHub(t, pool, filepath.Join(t.TempDir(), "files"))
}

func startLivingHub(t *testing.T, pool *pgxpool.Pool, filesDir string) livingHub {
	t.Helper()
	settings := config.Hub{Environment: config.Production, FilesDir: filesDir, DatabaseURL: pool.Config().ConnString()}
	made := livingHub{tailnet: tailnet{hub: New(settings, pool, slog.New(slog.DiscardHandler))}, pool: pool, filesDir: filesDir}
	ctx, stop := context.WithCancel(t.Context())
	var living sync.WaitGroup
	made.stop = func() {
		stop()
		living.Wait()
	}
	for _, module := range made.hub.modules {
		switch module.(type) {
		case *files.Service, *backups.Service:
			living.Go(func() {
				if err := module.Run(ctx); err != nil && ctx.Err() == nil {
					t.Error(err)
				}
			})
		}
	}
	t.Cleanup(made.stop)
	return made
}

func (h livingHub) state(t *testing.T) backups.BackupState {
	t.Helper()
	recorder := httptest.NewRecorder()
	h.handlerFor(owner).ServeHTTP(recorder, requestTo(t, http.MethodGet, "/backup-state", ""))
	coretest.WantStatus(t, recorder.Code, http.StatusOK)
	return coretest.Decode[backups.BackupState](t, recorder.Body.Bytes())
}

func (h livingHub) save(t *testing.T) string {
	t.Helper()
	before := h.state(t).Last
	if before != nil {
		time.Sleep(time.Until(before.CreatedAt.Add(time.Second)))
	}
	coretest.WantStatus(t, h.send(t, owner, http.MethodPost, "/backups", ""), http.StatusAccepted)
	var state backups.BackupState
	until.True(t, "a new backup", func() bool {
		state = h.state(t)
		return state.Last != nil && !state.Running && (before == nil || state.Last.Name != before.Name)
	})
	if state.Problem != nil {
		t.Fatal(state.Problem.Reason)
	}
	return state.Last.Name
}

func (h livingHub) keepCopies(t *testing.T, folder string) (stop func()) {
	t.Helper()
	server := httptest.NewServer(h.handlerFor(desk))
	t.Cleanup(server.Close)
	settings := config.Node{HubURL: server.URL, KeepBackups: true}
	logger := slog.New(slog.DiscardHandler)
	executor := copies.New(settings, func() (string, error) { return folder, nil }, logger)
	linked, err := node.New(t.Context(), settings, []node.Executor{executor}, logger)
	if err != nil {
		t.Fatal(err)
	}
	ctx, unlink := context.WithCancel(t.Context())
	ended := make(chan error, 1)
	go func() { ended <- linked.Run(ctx) }()
	stop = sync.OnceFunc(func() {
		unlink()
		if err := until.Received(t, ended); err != nil {
			t.Error(err)
		}
	})
	t.Cleanup(stop)
	until.True(t, "the link", func() bool { return h.lists(t, desk) })
	return stop
}

func (h livingHub) wantCopy(t *testing.T, folder, name string) *backup.Vault {
	t.Helper()
	until.True(t, "the copy", func() bool {
		keepers := h.state(t).Copies.Keepers
		return len(keepers) == 1 && keepers[0].NodeID == desk.DeviceID && keepers[0].Backup == name && keepers[0].CopiedAt != nil
	})
	var id uuid.UUID
	if err := h.pool.QueryRow(t.Context(), "SELECT id FROM hub_identity").Scan(&id); err != nil {
		t.Fatal(err)
	}
	vault, err := backup.OpenCopies(folder, id)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = vault.Close() })
	if isWhole, err := vault.IsWhole(name); !isWhole || err != nil {
		t.Fatalf("IsWhole() = %v, %v", isWhole, err)
	}
	return vault
}

func (h livingHub) keepFile(t *testing.T, content []byte) (id string) {
	t.Helper()
	sender := computer{tailnet: h.tailnet, caller: desk}
	created := sender.ask(t, http.MethodPost, "/uploads", "request-1", map[string]any{"name": "holiday.mov", "sizeBytes": len(content), "sha256": sumOf(content)})
	coretest.WantStatus(t, created.status, http.StatusCreated)
	id = coretest.Decode[files.Upload](t, created.body).ID
	request := requestTo(t, http.MethodPatch, "/uploads/"+id, string(content))
	request.Header.Set("Content-Type", "application/offset+octet-stream")
	request.Header.Set("Upload-Offset", "0")
	recorder := httptest.NewRecorder()
	h.handlerFor(desk).ServeHTTP(recorder, request)
	coretest.WantStatus(t, recorder.Code, http.StatusNoContent)
	return id
}

func TestAComputerKeepsCopiesByItselfOnceThePhoneAllowsIt(t *testing.T) {
	t.Parallel()
	hub := newLivingHub(t)
	folder := filepath.Join(t.TempDir(), "backups")
	hub.keepCopies(t, folder)
	hub.save(t)
	if copied, err := os.ReadDir(folder); !os.IsNotExist(err) {
		t.Fatalf("a computer that nobody allowed has %v, %v", copied, err)
	}
	if keepers := hub.state(t).Copies.Keepers; len(keepers) != 0 {
		t.Fatalf("keepers %+v", keepers)
	}
	trust := "/nodes/" + desk.DeviceID + "/trust/" + string(backuplink.Capability)
	coretest.WantStatus(t, hub.send(t, owner, http.MethodPut, trust, ""), http.StatusNoContent)
	hub.wantCopy(t, folder, hub.state(t).Last.Name)

	content := movie()
	hub.keepFile(t, content)
	vault := hub.wantCopy(t, folder, hub.save(t))
	stored, err := vault.OpenContent(sumOf(content))
	if err != nil {
		t.Fatal(err)
	}
	_ = stored.Close()

	coretest.WantStatus(t, hub.send(t, owner, http.MethodDelete, trust, ""), http.StatusNoContent)
	refused := computer{tailnet: hub.tailnet, caller: desk}.ask(t, http.MethodGet, "/backup-contents/"+sumOf(content), "", nil)
	coretest.WantStatus(t, refused.status, http.StatusForbidden)
	var problem struct {
		Detail string `json:"detail"`
	}
	if err := json.Unmarshal(refused.body, &problem); err != nil || problem.Detail == "" {
		t.Fatalf("the refusal says %q, %v", refused.body, err)
	}
}
