package hub

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/notifications"
)

type mirroringExecutor struct {
	sent    chan nodelink.MirroredNotification
	answers chan error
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
			e.answers <- hub.Call(ctx, nodelink.MethodNotificationsMirror, content, nil)
		}
	}
}

func (e mirroringExecutor) mirror(t *testing.T, app, body string) {
	t.Helper()
	e.sent <- nodelink.MirroredNotification{Platform: "linux", AppID: app, Title: "Ann", Body: body, PostedAt: time.Now()}
	if err := <-e.answers; err != nil {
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
