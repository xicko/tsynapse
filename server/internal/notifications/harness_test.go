package notifications

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/url"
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
	"github.com/xicko/tsynapse/server/internal/identity"
)

const chatCopies = "org.sample.torch:com.example.chat, Net.Invented.Ruler : com.example.chat"

var (
	phone  = identity.Caller{Login: "me@example.com", DeviceID: "phone1", DeviceName: "phone.example.ts.net"}
	tablet = identity.Caller{Login: "me@example.com", DeviceID: "tablet1", DeviceName: "tablet.example.ts.net"}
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

type fakeStore struct {
	mutex sync.Mutex
	find  func(ctx context.Context, appID string) (appDetails, error)
	asked []string
}

func (f *fakeStore) Find(ctx context.Context, appID string) (appDetails, error) {
	f.mutex.Lock()
	f.asked = append(f.asked, appID)
	find := f.find
	f.mutex.Unlock()
	return find(ctx, appID)
}

func (f *fakeStore) answer(details appDetails, err error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.find = func(context.Context, string) (appDetails, error) { return details, err }
}

func (f *fakeStore) requests() []string {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return slices.Clone(f.asked)
}

type harness struct {
	*coretest.Fixture
	service  *Service
	database *pgxpool.Pool
	clock    *clock
	logs     *logBuffer
	store    *fakeStore
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	database := databasetest.New(t)
	h := &harness{
		Fixture:  coretest.New(database),
		database: database,
		clock:    &clock{value: time.Date(2030, 5, 1, 12, 0, 0, 0, time.UTC)},
		logs:     &logBuffer{},
		store:    &fakeStore{},
	}
	h.store.answer(appDetails{}, errAppNotFound)
	h.Devices.Items = []core.Device{{ID: phone.DeviceID}, {ID: tablet.DeviceID}}
	h.Dependencies.Now = h.clock.now
	h.Dependencies.Logger = slog.New(slog.NewJSONHandler(h.logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	h.Dependencies.Config.NotificationRetention = 30 * 24 * time.Hour
	h.service = h.newService()
	return h
}

func (h *harness) newService() *Service {
	service := New(h.Dependencies)
	service.apps.store = h.store
	return service
}

func (h *harness) alias(t *testing.T, pairs string) {
	t.Helper()
	if err := h.Dependencies.Config.AppAliases.UnmarshalText([]byte(pairs)); err != nil {
		t.Fatal(err)
	}
	h.service = h.newService()
}

func (h *harness) serve(t *testing.T, caller identity.Caller) humatest.TestAPI {
	t.Helper()
	return coretest.Serve(t, h.service, caller)
}

func (h *harness) run(t *testing.T) (stop func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan error, 1)
	go func() { finished <- h.service.Run(ctx) }()
	stop = sync.OnceFunc(func() {
		cancel()
		if err := <-finished; err != nil {
			t.Errorf("Run() = %v", err)
		}
	})
	t.Cleanup(stop)
	return stop
}

func (h *harness) count(t *testing.T) int {
	t.Helper()
	var stored int
	if err := h.database.QueryRow(t.Context(), "SELECT count(*) FROM notifications").Scan(&stored); err != nil {
		t.Fatal(err)
	}
	return stored
}

func message(changes map[string]any) map[string]any {
	content := map[string]any{
		"platform":     "android",
		"appId":        "com.example.chat",
		"title":        "Ann",
		"body":         "See you at six",
		"conversation": "Family",
		"postedAt":     "2030-05-01T11:59:58Z",
	}
	for key, value := range changes {
		content[key] = value
	}
	return content
}

func mirror(t *testing.T, api humatest.TestAPI, caller identity.Caller, changes map[string]any) MirrorResult {
	t.Helper()
	response := api.Post("/devices/"+caller.DeviceID+"/notifications", message(changes))
	coretest.WantStatus(t, response.Code, http.StatusOK)
	return coretest.Decode[MirrorResult](t, response.Body.Bytes())
}

func wantOutcome(t *testing.T, got MirrorResult, want string) {
	t.Helper()
	if got.Outcome != want || (got.NotificationID != "") != (want == outcomeStored) {
		t.Fatalf("mirrored with %+v, want the outcome %s", got, want)
	}
}

func list(t *testing.T, api humatest.TestAPI, query url.Values) core.Page[Notification] {
	t.Helper()
	response := api.Get("/notifications?" + query.Encode())
	coretest.WantStatus(t, response.Code, http.StatusOK)
	return coretest.Decode[core.Page[Notification]](t, response.Body.Bytes())
}

func bodies(page core.Page[Notification]) string {
	found := make([]string, 0, len(page.Items))
	for _, item := range page.Items {
		found = append(found, item.Body)
	}
	return strings.Join(found, ",")
}

func block(t *testing.T, api humatest.TestAPI, kind, pattern, deviceID string) NotificationRule {
	t.Helper()
	body := map[string]any{"kind": kind, "pattern": pattern}
	if deviceID != "" {
		body["deviceId"] = deviceID
	}
	response := api.Post("/notification-rules", body)
	coretest.WantStatus(t, response.Code, http.StatusCreated)
	return coretest.Decode[NotificationRule](t, response.Body.Bytes())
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
