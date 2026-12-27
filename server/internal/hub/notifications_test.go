package hub

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/notifications"
	"github.com/xicko/tsynapse/server/internal/until"
)

type mirroringExecutor struct {
	sent    chan nodelink.MirroredNotification
	answers chan error
	batches chan nodelink.MirrorBatch
	receipt chan nodelink.MirrorReceipt
}

func (e mirroringExecutor) Capability() nodelink.Capability {
	return nodelink.CapabilityNotifications
}
func (e mirroringExecutor) Available(context.Context) error                  { return nil }
func (e mirroringExecutor) Handlers(node.Caller) map[string]nodelink.Handler { return nil }

func (e mirroringExecutor) Run(ctx context.Context, hub node.Caller) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case content := <-e.sent:
			tell(ctx, e.answers, hub.Call(ctx, nodelink.MethodNotificationsMirror, content, nil))
		case batch := <-e.batches:
			var receipt nodelink.MirrorReceipt
			tell(ctx, e.answers, hub.Call(ctx, nodelink.MethodNotificationsMirrorBatch, batch, &receipt))
			tell(ctx, e.receipt, receipt)
		}
	}
}

func tell[T any](ctx context.Context, listener chan<- T, news T) {
	select {
	case listener <- news:
	case <-ctx.Done():
	}
}

func (e mirroringExecutor) mirror(t *testing.T, app, body string) {
	t.Helper()
	e.sent <- nodelink.MirroredNotification{Platform: "linux", AppID: app, Title: "Ann", Body: body, PostedAt: time.Now()}
	if err := until.Received(t, e.answers); err != nil {
		t.Fatalf("the hub answered %v", err)
	}
}

func (n tailnet) notifications(t *testing.T, caller identity.Caller) []notifications.Notification {
	t.Helper()
	recorder := httptest.NewRecorder()
	n.handlerFor(caller).ServeHTTP(recorder, requestTo(t, http.MethodGet, "/notifications", ""))
	coretest.WantStatus(t, recorder.Code, http.StatusOK)
	return coretest.Decode[core.Page[notifications.Notification]](t, recorder.Body.Bytes()).Items
}

func TestALinkedComputerMirrorsAndObeysTheRules(t *testing.T) {
	t.Parallel()
	pool := databasetest.New(t)
	if _, err := pool.Exec(t.Context(), "INSERT INTO devices (id, name, hostname, os, addresses, online) VALUES ('desk', 'desk.example.ts.net', 'desk', 'linux', '{100.64.0.8}', true)"); err != nil {
		t.Fatal(err)
	}
	computer := identity.Caller{Login: "me@example.com", DeviceID: "desk", DeviceName: "desk.example.ts.net"}
	phone := identity.Caller{Login: "me@example.com", DeviceID: "phone", DeviceName: "phone.example.ts.net"}
	settings := config.Hub{Environment: config.Production, NotificationRetention: time.Hour}
	network := tailnet{hub: New(settings, pool, slog.New(slog.DiscardHandler))}
	coretest.WantStatus(t, network.post(t, phone, "/notification-rules", `{"kind":"app","pattern":"org.example.Bank","deviceId":"desk"}`), http.StatusCreated)

	executor := mirroringExecutor{sent: make(chan nodelink.MirroredNotification), answers: make(chan error)}
	network.link(t, computer, executor)
	executor.mirror(t, "org.example.Bank", "code 123456")
	longest := strings.Repeat("<", 10_000)
	executor.mirror(t, "org.example.Chat", "See you at six")
	executor.mirror(t, "org.example.Chat", longest)

	found := network.notifications(t, phone)
	if len(found) != 2 || found[0].Body != longest || found[1].DeviceID != "desk" || found[1].AppID != "org.example.Chat" || found[1].Body != "See you at six" {
		t.Fatalf("the phone sees %d notifications, want the two of the chat", len(found))
	}
}

func TestALinkedComputerHandsOverALargeBatchOnce(t *testing.T) {
	t.Parallel()
	pool := databasetest.New(t)
	if _, err := pool.Exec(t.Context(), "INSERT INTO devices (id, name, hostname, os, addresses, online) VALUES ('desk', 'desk.example.ts.net', 'desk', 'linux', '{100.64.0.8}', true)"); err != nil {
		t.Fatal(err)
	}
	computer := identity.Caller{Login: "me@example.com", DeviceID: "desk", DeviceName: "desk.example.ts.net"}
	settings := config.Hub{Environment: config.Production, NotificationRetention: 14 * 24 * time.Hour}
	network := tailnet{hub: New(settings, pool, slog.New(slog.DiscardHandler))}
	executor := mirroringExecutor{answers: make(chan error), batches: make(chan nodelink.MirrorBatch), receipt: make(chan nodelink.MirrorReceipt)}
	network.link(t, computer, executor)

	batch := nodelink.MirrorBatch{QueueID: uuid.NewString(), SentAt: time.Now(), Remaining: 7}
	for number := range 100 {
		batch.Items = append(batch.Items, nodelink.MirroredItem{Sequence: int64(number + 1), Content: nodelink.MirroredNotification{
			Platform: "linux", AppID: "org.example.Chat", Title: strconv.Itoa(number), Body: strings.Repeat("<", 6_000),
			PostedAt: time.Now().Add(time.Duration(number-200) * time.Hour),
		}})
	}
	for range 2 {
		executor.batches <- batch
		if err := until.Received(t, executor.answers); err != nil {
			t.Fatalf("the hub answered %v", err)
		}
		if receipt := until.Received(t, executor.receipt); receipt.LastSequence != 100 || receipt.Refused != 0 {
			t.Fatalf("receipt = %+v", receipt)
		}
	}
	if found := network.notifications(t, computer); len(found) != 30 || found[0].Title != "99" || found[29].Title != "70" {
		t.Fatalf("the first page has %d notifications", len(found))
	}
}
