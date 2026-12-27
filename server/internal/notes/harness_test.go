package notes

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
)

var (
	phone  = identity.Caller{Login: "me@example.com", DeviceID: "phone1", DeviceName: "phone.example.ts.net"}
	tablet = identity.Caller{Login: "me@example.com", DeviceID: "tablet1", DeviceName: "tablet.example.ts.net"}
)

type publishedEvent struct {
	Type   events.Type
	Data   any
	Stored int
}

type eventLog struct {
	mutex     sync.Mutex
	database  *pgxpool.Pool
	published []publishedEvent
}

func (l *eventLog) Publish(eventType events.Type, data any) {
	stored := -1
	_ = l.database.QueryRow(context.Background(), "SELECT count(*) FROM notes").Scan(&stored)
	l.mutex.Lock()
	defer l.mutex.Unlock()
	l.published = append(l.published, publishedEvent{Type: eventType, Data: data, Stored: stored})
}

func (l *eventLog) all() []publishedEvent {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	return slices.Clone(l.published)
}

type pushFunc func(ctx context.Context, message core.Message) error

func (f pushFunc) Send(ctx context.Context, message core.Message) error {
	return f(ctx, message)
}

func (pushFunc) Withdraw(...string) {}

func (pushFunc) WithdrawItems(...string) {}

func (pushFunc) WithdrawFrom(string, string) {}

func (pushFunc) Nudge(string, core.NudgeAbout) {}

func (pushFunc) ShowWork(map[string]string, time.Time) {}

type screens []string

func (s screens) ShowMessages(context.Context) ([]string, error) {
	return s, nil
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
	events       *eventLog
	push         *coretest.Push
	devices      *coretest.Devices
	logs         *logBuffer
	now          time.Time
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	database := databasetest.New(t)
	fixture := coretest.New(database)
	h := &harness{
		dependencies: fixture.Dependencies,
		database:     database,
		events:       &eventLog{database: database},
		push:         fixture.Push,
		logs:         &logBuffer{},
		now:          time.Date(2030, 5, 1, 12, 0, 0, 0, time.UTC),
	}
	h.dependencies.Events = h.events
	h.dependencies.Logger = slog.New(slog.NewTextHandler(h.logs, nil))
	h.dependencies.Now = func() time.Time { return h.now }
	fixture.Devices.Items = []core.Device{
		{ID: "phone1", Name: "phone.example.ts.net", ReceivesChats: true},
		{ID: "tablet1", Name: "tablet.example.ts.net", ReceivesChats: true},
		{ID: "desk1", Name: "desk.example.ts.net"},
		{ID: "rack1", Name: "rack.example.ts.net"},
	}
	h.devices = fixture.Devices
	h.service = New(h.dependencies)
	h.service.UseScreens(screens{"desk1"})
	return h
}

func (h *harness) pushWith(push pushFunc) {
	h.dependencies.Push = push
	h.service = New(h.dependencies)
}

func (h *harness) serve(t *testing.T, caller identity.Caller) humatest.TestAPI {
	t.Helper()
	return coretest.Serve(t, h.service, caller)
}

func (h *harness) wantNoTrace(t *testing.T) {
	t.Helper()
	if items := list(t, h.serve(t, phone), "").Items; len(items) != 0 {
		t.Errorf("%d notes were stored", len(items))
	}
	if published := h.events.all(); len(published) != 0 {
		t.Errorf("published %+v", published)
	}
	if sent := h.push.Sent(); len(sent) != 0 {
		t.Errorf("pushed %d messages", len(sent))
	}
}

func send(t *testing.T, api humatest.TestAPI, body string) Note {
	t.Helper()
	response := api.Post("/notes", map[string]any{"body": body})
	coretest.WantStatus(t, response.Code, http.StatusCreated)
	return coretest.Decode[Note](t, response.Body.Bytes())
}

func list(t *testing.T, api humatest.TestAPI, query string) core.Page[Note] {
	t.Helper()
	response := api.Get("/notes" + query)
	coretest.WantStatus(t, response.Code, http.StatusOK)
	return coretest.Decode[core.Page[Note]](t, response.Body.Bytes())
}

func bodies(page core.Page[Note]) string {
	found := make([]string, 0, len(page.Items))
	for _, item := range page.Items {
		found = append(found, item.Body)
	}
	return strings.Join(found, ",")
}
