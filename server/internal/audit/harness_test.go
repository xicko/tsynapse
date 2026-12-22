package audit

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/identity"
)

type clock struct {
	mutex sync.Mutex
	value time.Time
}

func (c *clock) now() time.Time {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return c.value
}

func (c *clock) advance(duration time.Duration) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.value = c.value.Add(duration)
}

type logBuffer struct {
	mutex sync.Mutex
	text  bytes.Buffer
}

func (b *logBuffer) Write(line []byte) (int, error) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.text.Write(line)
}

func (b *logBuffer) String() string {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.text.String()
}

type harness struct {
	service      *Service
	dependencies core.Dependencies
	database     *pgxpool.Pool
	clock        *clock
	logs         *logBuffer
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	database := databasetest.New(t)
	h := &harness{
		dependencies: coretest.New(database).Dependencies,
		database:     database,
		clock:        &clock{value: time.Date(2030, 5, 1, 12, 0, 0, 0, time.UTC)},
		logs:         &logBuffer{},
	}
	h.dependencies.Now = h.clock.now
	h.dependencies.Logger = slog.New(slog.NewTextHandler(h.logs, nil))
	h.service = New(h.dependencies)
	return h
}

func (h *harness) record(t *testing.T, target string) {
	t.Helper()
	ctx := identity.WithCaller(t.Context(), coretest.Caller)
	if err := h.service.Record(ctx, "device.wake", target, core.Succeeded); err != nil {
		t.Fatal(err)
	}
}

func (h *harness) list(t *testing.T, query string) core.Page[AuditEntry] {
	t.Helper()
	response := coretest.Serve(t, h.service, coretest.Caller).Get("/audit-entries" + query)
	coretest.WantStatus(t, response.Code, http.StatusOK)
	return coretest.Decode[core.Page[AuditEntry]](t, response.Body.Bytes())
}

func (h *harness) targets(t *testing.T) string {
	t.Helper()
	return targets(h.list(t, ""))
}

func (h *harness) execute(t *testing.T, statement string) {
	t.Helper()
	if _, err := h.database.Exec(t.Context(), statement); err != nil {
		t.Fatal(err)
	}
}

func targets(page core.Page[AuditEntry]) string {
	found := make([]string, 0, len(page.Items))
	for _, item := range page.Items {
		found = append(found, item.Target)
	}
	return strings.Join(found, ",")
}

func inBackground(t *testing.T, run func(ctx context.Context)) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		run(ctx)
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case <-finished:
		case <-time.After(10 * time.Second):
			t.Error("the service did not stop")
		}
	})
}

func eventually(t *testing.T, what string, reached func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if reached() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("never happened: %s", what)
}
